package reports

import (
	"github.com/shopspring/decimal"
)

type XRow struct {
	Style string // group | sub | line | total
	Cells []string
}

type XTable struct {
	Title string
	Label string
	Columns []string
	Rows []XRow
	Notes []string
	nLead int  // jumlah kolom teks di kiri, sisanya kolom angka
}

func (x *XTable) add(style string, lead []string, nums ...string) {
	cells := make([]string, x.nLead)
	copy(cells, lead)
	x.Rows = append (x.Rows, XRow{
		Style : style,
		Cells : append(cells, nums...)})
}

func m(d decimal.Decimal) string { return d.StringFixed(2) }


func dash(s string) string {
	if s == "" {
		return "-"
	}
	return s
 }

func (r Result) Export() XTable {
	if r.Type == "profit-loss" {
		return r.exportPL()
	}
	return r.exportMonthly()
}

func (r Result) exportPL() XTable {
	x := XTable{
		Title : r.Title,
		Label : r.Label,
		Notes : r.Notes,
		nLead : 4,
		Columns : []string{"Kode SO", "Dokumen", "Tanggal", "Status", "Pemasukan", "Pengeluaran", "Selisih"}}

		for _, g := range r.Groups {
			x.add("group", []string{soLabel(g.SO)}, m(g.TotalIn), m(g.TotalOut), m(g.Diff))

		for _, l := range g.Income {
			x.add("line", []string{"", l.Doc + " (" + l.Party + ")", l.Date, dash(l.Status)},"", m(l.Amount), "")
		}

		for _, l := range g.Expense {
			x.add ("line", []string{"", l.Doc + " (" + l.Party + ")", l.Date, dash(l.Status)}, "", m(l.Amount), "")
		}
	}

	s := r.Summary
	x.add("total",  []string{"TOTAL"}, m(s.TotalIn), m(s.TotalOut), m(s.Diff))
	return x
}

func (r Result) exportMonthly() XTable {
	x := XTable{
		Title : r.Title,
		Label : r.Label,
		Notes : r.Notes,
		nLead : 5,
		Columns : []string{"Periode", "Kode SO", "Dokumen", "Tanggal", "Status", "Pemasukan", "Pengeluaran", "Selisih", "Saldo"}}
	x.add("sub", []string{"Saldo Awal"},"", "", "", m(r.Opening))

	for _, b := range r.Months {
		x.add("group", []string{b.Period}, m(b.In), m(b.Out), m(b.Diff), m(b.Closing))

		for _, g := range b.SOs {
			x.add("sub", []string{"", soLabel(g.SO)}, m(g.TotalIn), m(g.TotalOut), m(g.Diff), "")
		for _, l := range g.Income { 
			x.add("line", []string{"", "", l.Doc, l.Date, dash(l.Status)}, m(l.Amount), "", "", "")
			}

		for _, l := range g.Expense { 
			x.add("line", []string{"", "", l.Doc, l.Date, dash(l.Status)}, "", m(l.Amount), "", "")
			}
		}
	}
	s := r.Summary
	x.add("total", []string{"TOTAL"}, m(s.TotalIn), m(s.TotalOut), m(s.Diff), m(r.Closing))
	return x
}