package reports

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/adifsndri2/Aplikasi-Keuangan-Internal-Golang/tree/develop/finApp/cmd/internal/auth"
	"github.com/adifsndri2/Aplikasi-Keuangan-Internal-Golang/tree/develop/finApp/cmd/internal/model"
)

const xslxType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"

type Handler struct{ db *gorm.DB }

func New(db *gorm.DB) *Handler { return &Handler{db} }

func (h *Handler) Generate(kind string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var p Params
		if err := c.ShouldBindJSON(&p); err != nil {
			c.JSON(400, gin.H{"error": "input tidak valid"})
			return
		}
		var res Result
		var err error
		switch kind {
		case "profit-loss":
			res, err = ProfitLoss(h.db, p, time.Now())
		case "forecast":
			res, err = Forecasting(h.db, p, time.Now())
		case "cashflow":
			res, err = CashFlow(h.db, p, time.Now())
		default:
			c.JSON(http.StatusBadRequest, gin.H{"error": "jenis laporan tidak dikenal"})
			return
		}

		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		pj, err := json.Marshal(p)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal menyimpan parameter laporan"})
			return
		}
		rj, err := json.Marshal(res)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal menyimpan hasil laporan"})
			return
		}
		rep := model.Report{
			Type:      kind,
			Params:    string(pj),
			Result:    string(rj),
			CreatedBy: c.GetUint("uid"),
		}
		if h.db.Create(&rep).Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal menyimpan laporan"})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"report_id": rep.ID,
			"result":    res,
		})
	}
}

func canAccessReport(role, reportType string) bool {
	if role == auth.RoleAdmin {
		return true
	}
	return reportType == "forecast" && (role == auth.RolePurchasing || role == auth.RoleAccounting)
}

func (h *Handler) load(c *gin.Context) (model.Report, Result, bool) {
	var rep model.Report
	var res Result
	if h.db.Where("id = ?", c.Param("id")).First(&rep).Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "laporan tidak ditemukan"})
		return rep, res, false
	}
	if !canAccessReport(c.GetString("role"), rep.Type) {
		c.JSON(http.StatusForbidden, gin.H{"error": "akses ditolak untuk jenis laporan ini"})
		return rep, res, false
	}
	if json.Unmarshal([]byte(rep.Result), &res) != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "data laporan tidak valid"})
		return rep, res, false
	}
	return rep, res, true
}

func (h *Handler) Get(c *gin.Context) {
	if rep, res, ok := h.load(c); ok {
		c.JSON(http.StatusOK, gin.H{
			"report_id": rep.ID,
			"result":    res,
		})
	}
}

func (h *Handler) Export(c *gin.Context) {
	rep, res, ok := h.load(c)
	if !ok {
		return
	}
	x := res.Export()
	var b []byte
	var err error
	var ctype, ext string
	switch c.DefaultQuery("format", "pdf") {
	case "pdf":
		b, err = ToPDF(x)
		ctype, ext = "application/pdf", "pdf"
	case "xlsx":
		b, err = ToXLSX(x)
		ctype, ext = xslxType, "xlsx"
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "format harus pdf atau xlsx"})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal membuat file"})
		return
	}
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s_%d.%s"`, rep.Type, rep.ID, ext))
	c.Data(http.StatusOK, ctype, b)
}
