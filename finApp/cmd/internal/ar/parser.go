package ar

import (
	"strings"

	"github.com/shopspring/decimal"
	"github.com/gin-gonic/gin"

	"github.com/adifsndri2/Aplikasi-Keuangan-Internal-Golang/tree/develop/finApp/cmd/internal/model"
	"github.com/adifsndri2/Aplikasi-Keuangan-Internal-Golang/tree/develop/finApp/cmd/internal/xl"
)

type Row struct {
	Line     int
	Data     model.ARTransaction
	Errors   []string
	Warnings []string
}

func (r Row) Status() string {
	switch{
	case len(r.Errors) > 0 :
		return "Error"
	case len(r.Warnings) > 0 :
		return "Warning"
	}
	return "Valid"
}

func (r Row) Note() string {
	return strings.Join(append(append([]string{}, r.Errors...), r.Warnings...), "; ")
}

func (r Row) View() gin.H {
	d := r.Data
	return gin.H{
		"line": r.Line,
		"document_no": d.DocumentNo,
		"so_code": d.SOCode,
		"partner_name": d.PartnerName,
		"sales_name" : d.SalesName,
		"creation_date": xl.FmDate(d.CreationDate),
		"document_status" : d.DocumentStatus, 
		"payment_status" : d.PaymentStatus,
		"total_amount": d.TotalAmount.StringFixed(2),
		"status" : r.Status(), 
		"note" : r.Note(),
	}
}

func Parse(path string) ([]Row, xl.Totals, error) {
	sheet, err := xl.Open(path)
	if err != nil {
		return nil, xl.Totals{}, err
	}
	idx, err := xl.Header(sheet,
		"Order Reference", 
		"Creation Date",
		"Costumer",
		"Total",
		"Status")

	if err != nil {
		return nil, xl.Totals{}, err
	}
	var tot xl.Totals
	tot.File = xl.SumColoumn(sheet, idx, "Total")
	var out []Row
	seen := map[string]bool{}
	for i, r := range sheet[1:] {
		d := model.ARTransaction{
			DocumentNo : xl.Cell(r, idx, "Order Reference"),
			PartnerName : xl.Cell(r, idx, "Costumer"),
			SalesName : xl.Cell(r, idx, "Salesperson"),
			DocumentStatus : xl.Cell(r, idx, "Status"),
		}
		d.SOCode = xl.NormalizeSO(xl.Cell(r, idx, "Kode SO"))
		if d.SOCode == "" {
			d.SOCode = xl.NormalizeSO(d.DocumentNo)
		}
		if d.DocumentNo == "" && d.PartnerName == "" {
			continue
		}
		row := Row{Line: i + 2}
		fail := func(m string) { row.Errors = append (row.Errors, m)}
		warn := func(m string) { row.Warnings = append (row.Warnings, m)}

		switch {
		case d.DocumentNo == "" :
			fail("Order Reference Kosong")
		case seen[d.DocumentNo]:
			fail("Order Reference Duplikat di File")
		default:
			seen[d.DocumentNo] = true
		}
		if d.PartnerName == "" {
			fail("Costumer Kosong")
		}
		if d.DocumentStatus == "" {
			fail("Status Kosong")
		}

		var e error
		if d.CreationDate, e = xl.Date(xl.Cell(r, idx, "Creation Date"));
		e != nil {
			fail("Creation Date tidak valid")
		}
		if d.TotalAmount, e = xl.Money(xl.Cell(r, idx, "Creation Date")); e != nil {
			fail("Creation Date tidak valid")
		}
		d.TotalAmount, e = xl.Money(xl.Cell(r, idx, "Total"))
		totalOK := e == nil

		switch {
			case !totalOK:
				fail("Total bukan angka")
			case d.TotalAmount.IsNegative():
				warn("Total bernilai negatif")
			case d.TotalAmount.LessThan(decimal.NewFromInt(1000)) :
				warn ("Total Sangat Kecil, Cek Mata uang atau Salah Input")
		}

		raw := xl.Cell(r,idx, "Payment Status")
		var known bool
		d.PaymentStatus, known = xl.PayStatus(raw)

		switch {
		case raw == "" :
			warn("Payment Status Kosong, tampil -")
		case !known:
			warn("Payment Status tidak dikenal, tampil -")
		}

		if d.SOCode == "" {
			warn ("tidak ada kode SO, baris tidak dihitung di laporan")
		}

		tot.Row(d.TotalAmount, totalOK, len(row.Errors) > 0)
		row.Data = d
		out = append(out, row)
	}
	return out, tot, nil
	
}
