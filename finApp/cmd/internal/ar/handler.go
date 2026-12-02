package ar

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/adifsndri2/Aplikasi-Keuangan-Internal-Golang/tree/develop/finApp/cmd/internal/model"
	"github.com/adifsndri2/Aplikasi-Keuangan-Internal-Golang/tree/develop/finApp/cmd/internal/xl"
)

const (
	maxPreviewRows = 500
	xlsxType       = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
)

type Handler struct {
	DB *gorm.DB
}

func New(db *gorm.DB) *Handler { return &Handler{DB: db} }

func Head(s []string, n int) []string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

func existingNos(tx *gorm.DB, nos []string) (map[string]bool, error) {
	out := map[string]bool{}
	for i := 0; i < len(nos); i += 1000 {
		var got []string
		err := tx.Model(&model.ARTransaction{}).Where("document_no IN ?", nos[i:min(i+1000, len(nos))]).Pluck("document_no", &got).Error
		if err != nil {
			return nil, err
		}
		for _, n := range got {
			out[n] = true
		}
	}
	return out, nil
}

func (h *Handler) Preview(c *gin.Context) {
	fh, err := c.FormFile("file")
	if err != nil || !strings.HasSuffix(strings.ToLower(fh.Filename), ".xlsx") || fh.Size > 10<<20 {
		c.JSON(400, gin.H{"error": "File harus berupa .xlsx dan ukuran maksimal 10MB"})
		return
	}
	b := model.ImportBatch{Module: "AR", FileName: fh.Filename, Status: "PREVIEW", UpdatedBy: c.GetUint("uid")}
	if h.DB.Create(&b).Error != nil {
		c.JSON(500, gin.H{"error": "Gagal membuat batch"})
		return
	}
	path := fmt.Sprintf("storage/uploads/ar_%d.xlsx", b.ID)
	if c.SaveUploadedFile(fh, path) != nil {
		c.JSON(500, gin.H{"error": "Gagal menyimpan file"})
		return
	}
	rows, tot, err := Parse(path)
	if err != nil {
		c.JSON(422, gin.H{"error": err.Error()})
		return
	}
	valid, invalid, noSO := 0, 0, 0
	var nos, errs, warns []string
	views := make([]gin.H, 0, len(rows))
	for _, r := range rows {
		views = append(views, r.View())
		if r.Data.SOCode == "" {
			noSO++
		}
		if len(r.Errors) > 0 {
			invalid++
			errs = append(errs, fmt.Sprintf("baris %d: %s", r.Line, strings.Join(r.Errors, "; ")))
			continue
		}
		valid++
		nos = append(nos, r.Data.DocumentNo)
		for _, w := range r.Warnings {
			warns = append(warns, fmt.Sprintf("baris %d (%s): %s", r.Line, r.Data.DocumentNo, w))
		}
	}
	truncated := len(views) > maxPreviewRows
	if truncated {
		views = views[:maxPreviewRows]
	}
	existing, err := existingNos(h.DB, nos)
	if err != nil {
		c.JSON(500, gin.H{"error": "Gagal memeriksa nomor dokumen"})
		return
	}
	h.DB.Model(&b).Update("row_count", len(rows))
	c.JSON(200, gin.H{
		"batch_id":      b.ID,
		"valid":         valid,
		"invalid":       invalid,
		"without_so":    noSO,
		"already_in_db": len(existing),
		"totals": gin.H{
			"file":     tot.File.StringFixed(2),
			"valid":    tot.Valid.StringFixed(2),
			"rejected": tot.Rejected.StringFixed(2),
			"matched":  tot.Matched()},
		"rows":           views,
		"rows_truncated": truncated,
		"errors":         Head(errs, 20),
		"warnings":       Head(warns, 20),
	})
}

func (h *Handler) Commit(c *gin.Context) {
	var in struct {
		BatchID uint   `json:"batch_id"`
		Mode    string `json:"mode"`
	}
	var b model.ImportBatch
	if c.ShouldBindJSON(&in) != nil || h.DB.First(&b, in.BatchID).Error != nil ||
		b.Module != "AR" || b.Status != "PREVIEW" {
		c.JSON(400, gin.H{"error": "Batch tidak ditemukan atau tidak dalam status yang benar"})
		return
	}
	if in.Mode == "" {
		in.Mode = "append"
	}
	if in.Mode != "append" && in.Mode != "upsert" && in.Mode != "replace" {
		c.JSON(400, gin.H{"error": "Mode tidak valid"})
		return
	}
	if in.Mode == "replace" && c.GetString("role") != "ADMIN" {
		c.JSON(403, gin.H{"error": "Hanya admin yang dapat menggunakan mode replace"})
		return
	}
	rows, _, err := Parse(fmt.Sprintf("storage/uploads/ar_%d.xlsx", b.ID))
	if err != nil {
		c.JSON(422, gin.H{"error": err.Error()})
		return
	}
	var data []model.ARTransaction
	var nos []string
	for _, r := range rows {
		if len(r.Errors) == 0 {
			r.Data.ImportBatchID = b.ID
			data = append(data, r.Data)
			nos = append(nos, r.Data.DocumentNo)
		}
	}
	if len(data) == 0 {
		c.JSON(400, gin.H{"error": "Tidak ada data valid untuk diimpor"})
		return
	}
	var updated, deleted, skipped int64
	err = h.DB.Transaction(func(tx *gorm.DB) error {
		conflict := clause.OnConflict{DoNothing: true}
		switch in.Mode {
		case "replace":
			res := tx.Where("1 = 1").Delete(&model.ARTransaction{})
			if res.Error != nil {
				return res.Error
			}
			deleted = res.RowsAffected
		case "upsert":
			ex, err := existingNos(tx, nos)
			if err != nil {
				return err
			}
			updated = int64(len(ex))
			conflict = clause.OnConflict{
				Columns: []clause.Column{{Name: "document_no"}},
				DoUpdates: clause.AssignmentColumns([]string{
					"so_code", "partner_name", "sales_name", "creation_date", "document_status",
					"payment_status", "total_amount", "import_batch_id", "updated_at",
				}),
			}
		default:
			ex, err := existingNos(tx, nos)
			if err != nil {
				return err
			}
			skipped = int64(len(ex))
		}
		if err := tx.Clauses(conflict).CreateInBatches(data, 500).Error; err != nil {
			return err
		}
		return tx.Model(&b).Update("status", "COMMITTED").Error
	})
	if err != nil {
		c.JSON(500, gin.H{"error": "Gagal menyimpan data"})
		return
	}
	c.JSON(200, gin.H{
		"mode":               in.Mode,
		"inserted":           int64(len(data)) - updated - skipped,
		"updated":            updated,
		"skipped_duplicates": skipped,
		"deleted":            deleted,
	})
}

func (h *Handler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("per_page", "25"))
	page, size = max(page, 1), min(max(size, 1), 100)

	q := h.DB.Model(&model.ARTransaction{})
	if v := strings.TrimSpace(c.Query("q")); v != "" {
		q = q.Where("LOWER(document_no) LIKE ? ESCAPE '!'", xl.Like(v))
	}
	if v := strings.TrimSpace(c.Query("party")); v != "" {
		q = q.Where("LOWER(partner_name) LIKE ? ESCAPE '!'", xl.Like(v))
	}
	if v := strings.TrimSpace(c.Query("sales")); v != "" {
		q = q.Where("LOWER(sales_name) LIKE ? ESCAPE '!'", xl.Like(v))
	}
	if v := strings.TrimSpace(c.Query("status")); v != "" {
		q = q.Where("LOWER(document_status) LIKE ? ESCAPE '!'", xl.Like(v))
	}
	switch v := c.Query("payment_status"); v {
	case "paid", "unpaid":
		q = q.Where("payment_status = ?", v)
	case "-":
		q = q.Where("COALESCE(payment_status, '') = ''")
	}
	if so := xl.NormalizeSO(c.Query("so")); so != "" {
		q = q.Where("so_code = ?", so)
	}
	if v := xl.DateParam(c, "start_date"); v != "" {
		q = q.Where("creation_date >= ?", v)
	}
	if v := xl.DateParam(c, "end_date"); v != "" {
		q = q.Where("creation_date <= ?", v)
	}
	q = q.Session(&gorm.Session{})
	var total int64
	var items []model.ARTransaction
	if err := q.Count(&total).Error; err != nil {
		c.JSON(500, gin.H{"error": "Gagal menghitung total data"})
		return
	}
	if err := q.Order("creation_date DESC").Limit(size).Offset((page - 1) * size).Find(&items).Error; err != nil {
		c.JSON(500, gin.H{"error": "Gagal mengambil data"})
		return
	}
	c.JSON(200, gin.H{
		"items":    items,
		"total":    total,
		"page":     page,
		"per_page": size,
	})
}

func (h *Handler) Detail(c *gin.Context) {
	var t model.ARTransaction
	if h.DB.First(&t, c.Param("id")).Error != nil {
		c.JSON(404, gin.H{"error": "Data tidak ditemukan"})
		return
	}
	c.JSON(200, t)
}

func (h *Handler) Template(c *gin.Context) {
	b, err := xl.Template(
		[]string{"Order Reference", "Kode SO", "Customer", "Sales Name", "Creation Date", "Status", "Payment Status", "Total"},
		[]string{"S00017", "S00017", "PT Maju", "Andi", "2026-01-10", "Sales Order", "100000000", "Paid"})
	if err != nil {
		c.JSON(500, gin.H{"error": "Gagal membuat template"})
		return
	}
	c.Header("Content-Disposition", `attachment; filename="ar_template.xlsx"`)
	c.Data(200, xlsxType, b)
}
