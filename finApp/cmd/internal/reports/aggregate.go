package reports

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/adifsndri2/Aplikasi-Keuangan-Internal-Golang/tree/develop/finApp/cmd/internal/model"

	"gorm.io/gorm"
)

func load(db *gorm.DB, from, to time.Time) (inc, exp []Line, warns []string, err error) {
	var ar []model.ARTransaction
	if err = db.Where("creation_date >= ? AND creation_date <= ?", from, to).Find(&ar).Error; err != nil {
		return
	}
	for _, r := range ar {
		inc = append(inc,
			Line{
				SO:     r.SOCode,
				Doc:    r.DocumentNo,
				Party:  r.PartnerName,
				Date:   r.CreationDate.Format("2006-01-02"),
				Period: r.CreationDate.Format("2006-01"),
				Status: r.PaymentStatus,
				Amount: r.TotalAmount})
	}

	var ap []model.APTransaction
	if err = db.Where("order_deadline >= ? AND order_deadline <= ?", from, to).Find(&ap).Error; err != nil {
		return
	}

	for _, r := range ap {
		exp = append(exp,
			Line{
				SO:     r.SOCode,
				Doc:    r.DocumentNo,
				Party:  r.VendorName,
				Date:   r.OrderDeadline.Format("2006-01-02"),
				Period: r.OrderDeadline.Format("2006-01"),
				Status: r.PaymentStatus,
				Amount: r.DocumentTotal})
	}
	var n1, n2 int64
	if err = db.Model(&model.ARTransaction{}).
		Where("TRIM(COALESCE(so_code, '')) = '' AND creation_date >= ? AND creation_date <= ?", from, to).
		Count(&n1).Error; err != nil {
		return
	}
	if err = db.Model(&model.APTransaction{}).
		Where("TRIM(COALESCE(so_code, '')) = '' AND order_deadline >= ? AND order_deadline <= ?", from, to).
		Count(&n2).Error; err != nil {
		return
	}

	if n1 > 0 {
		warns = append(warns, fmt.Sprintf("%d baris pemasukan tanpa kode SO tetap dihitung pada kelompok Tanpa kode SO", n1))
	}

	if n2 > 0 {
		warns = append(warns, fmt.Sprintf("%d baris pengeluaran tanpa kode SO tetap dihitung pada kelompok Tanpa kode SO", n2))
	}
	return
}

func sortLines(ls []Line) {
	sort.SliceStable(ls, func(i, j int) bool {
		if ls[i].Date != ls[j].Date {
			return ls[i].Date < ls[j].Date
		}
		return ls[i].SO < ls[j].SO
	})
}

func groupBySO(inc, exp []Line) []SOGroup {
	m := map[string]*SOGroup{}
	get := func(SO string) *SOGroup {
		if g, ok := m[SO]; ok {
			return g
		}
		g := &SOGroup{SO: SO}
		m[SO] = g
		return g
	}

	for _, l := range inc {
		g := get(strings.TrimSpace(l.SO))
		g.Income = append(g.Income, l)
		g.TotalIn = g.TotalIn.Add(l.Amount)
	}
	for _, l := range exp {
		g := get(strings.TrimSpace(l.SO))
		g.Expense = append(g.Expense, l)
		g.TotalOut = g.TotalOut.Add(l.Amount)
	}

	out := make([]SOGroup, 0, len(m))
	for _, g := range m {
		g.Diff = g.TotalIn.Sub(g.TotalOut) // total pemasukan SO - total pengeluaran SO
		sortLines(g.Income)
		sortLines(g.Expense)
		out = append(out, *g)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].SO < out[j].SO
	})
	return out
}

func soLabel(code string) string {
	if strings.TrimSpace(code) == "" {
		return "Tanpa kode SO"
	}
	return code
}
