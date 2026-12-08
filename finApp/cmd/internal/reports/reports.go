package reports

import (
	"errors"
	"fmt"
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

const dateFmt = "2006-01-02"

func monthsBetween(from, to time.Time) []string {
	var out []string
	first := time.Date(from.Year(), from.Month(), 1, 0, 0, 0, 0, time.UTC)
	for t := first; !t.After(to); t = t.AddDate(0, 1, 0) {
		out = append(out, t.Format("2006-01"))
	}
	return out
}

func (p Params) span(kind string, now time.Time) (from, to time.Time, err error) {
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	from, to = time.Date(now.Year(), 1, 1, 0, 0, 0, 0, time.UTC), today
	if kind == "forecast" {
		from, to = today, today.AddDate(0, 6, 0)
	}

	if p.From != "" {
		if from, err = time.Parse(dateFmt, p.From); err != nil {
			return from, to, errors.New("from harus berformat YYYY-MM-DD")
		}
	}

	if p.To != "" {
		if to, err = time.Parse(dateFmt, p.To); err != nil {
			return from, to, errors.New("to harus berformat YYYY-MM-DD")
		}
	}

	if to.Before(from) {
		return from, to, errors.New("tanggal akhir tidak boleh sebelum tanggal mulai")
	}
	if len(monthsBetween(from, to)) > 36 {
		return from, to, errors.New("rentang maksimum 36 bulan")
	}
	return from, to, nil
}

func label(from, to time.Time) string {
	return fmt.Sprintf("Periode %s sampai %s", from.Format(dateFmt), to.Format(dateFmt))
}

func ProfitLoss(db *gorm.DB, p Params, now time.Time) (Result, error) {
	from, to, err := p.span("profit-loss", now)
	if err != nil {
		return Result{}, err
	}
	inc, exp, warn, err := load(db, from, to)
	if err != nil {
		return Result{}, err
	}
	groups := groupBySO(inc, exp)
	var in, out decimal.Decimal
	for _, g := range groups {
		in, out = in.Add(g.TotalIn), out.Add(g.TotalOut)
	}
	result := Result{
		Type:    "profit-loss",
		Title:   "Laporan Laba Rugi",
		Label:   label(from, to),
		Columns: []string{"Kode SO", "Pemasukan", "Pengeluaran", "Laba/Rugi"},
		Groups:  groups,
		Summary: Summary{
			TotalIn:  in,
			TotalOut: out,
			Diff:     in.Sub(out)},
		Warnings: warn,
		Notes: []string{
			"Pemasukan per Creation Date, pengeluaran per Order Deadline.",
			"Semua baris dihitung, apa pun statusnya. Baris tanpa kode SO dikelompokkan sebagai Tanpa kode SO.",
			"Paid atau Not Paid hanya label."}}
	for _, g := range groups {
		result.Rows = append(result.Rows, map[string]any{
			"period": soLabel(g.SO),
			"in":     g.TotalIn.StringFixed(2),
			"out":    g.TotalOut.StringFixed(2),
			"value":  g.Diff.StringFixed(2),
		})
	}
	return result, nil
}

func Forecasting(db *gorm.DB, p Params, now time.Time) (Result, error) {
	from, to, err := p.span("forecast", now)
	if err != nil {
		return Result{}, err
	}
	return monthly(db, "forecasting", "Laporan Forecasting", from, to, p.OpeningBalance)
}

func CashFlow(db *gorm.DB, p Params, now time.Time) (Result, error) {
	from, to, err := p.span("cashflow", now)
	if err != nil {
		return Result{}, err
	}
	return monthly(db, "cash-flow", "Laporan Arus Kas", from, to, p.OpeningBalance)
}

func monthly(db *gorm.DB, kind, title string, from, to time.Time, opening decimal.Decimal) (Result, error) {
	inc, exp, warns, err := load(db, from, to)
	if err != nil {
		return Result{}, err
	}
	incBy, expBy := map[string][]Line{}, map[string][]Line{}
	for _, l := range inc {
		incBy[l.Period] = append(incBy[l.Period], l)
	}
	for _, l := range exp {
		expBy[l.Period] = append(expBy[l.Period], l)
	}
	bal := opening
	var blocks []MouthBlock
	var totIn, totOut decimal.Decimal
	result := Result{
		Type:    kind,
		Title:   title,
		Label:   label(from, to),
		Columns: []string{"Periode", "Pemasukan", "Pengeluaran", "Saldo"},
		Opening: opening,
	}
	for _, m := range monthsBetween(from, to) {
		b := MouthBlock{
			Period:  m,
			Opening: bal,
			SOs:     groupBySO(incBy[m], expBy[m])}
		for _, g := range b.SOs {
			b.In, b.Out = b.In.Add(g.TotalIn), b.Out.Add(g.TotalOut)
		}
		b.Diff = b.In.Sub(b.Out)
		bal = bal.Add(b.Diff)
		b.Closing = bal
		totIn, totOut = totIn.Add(b.In), totOut.Add(b.Out)
		blocks = append(blocks, b)
		result.Rows = append(result.Rows, map[string]any{
			"period":    m,
			"in":        b.In.StringFixed(2),
			"out":       b.Out.StringFixed(2),
			"value":     b.Closing.StringFixed(2),
			"total_in":  totIn.StringFixed(2),
			"total_out": totOut.StringFixed(2),
		})
	}
	result.Months = blocks
	result.Closing = bal
	result.Summary = Summary{
		TotalIn:  totIn,
		TotalOut: totOut,
		Diff:     totIn.Sub(totOut),
	}
	result.Warnings = warns
	result.Notes = []string{
		"Selisih tidak memasukkan saldo awal. Saldo awal hanya memengaruhi saldo berjalan.",
		"Selisih per SO di tiap bulan bersifat parsial karena acuan tanggal pemasukan dan pengeluaran berbeda.",
		"Bulan pertama dan terakhir hanya memuat tanggal di dalam rentang yang dipilih.",
	}
	return result, nil
}
