package ap

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"

	"github.com/adifsndri2/Aplikasi-Keuangan-Internal-Golang/tree/develop/finApp/cmd/internal/model"
	"github.com/adifsndri2/Aplikasi-Keuangan-Internal-Golang/tree/develop/finApp/cmd/internal/xl"
)

type Row struct {
	Line   int
	Data   model.APTransaction
	Errors []string
	Warnings []string
}

func (r Row) Status() string {
	switch {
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
		"so_code" : d.SOCode, 
		"vendor_name": d.VendorName, 
		"buyer_name": d.BuyerName,
		"order_deadline": xl.FmDate(d.OrderDeadline),
		"document_status": d.DocumentStatus,
		"payment_status": d.PaymentStatus,
		"document_total": d.DocumentTotal.StringFixed(2),
		"status": r.Status(),
		"note": r.Note(),
	}
}

func Parse(path string) ([]Row,  xl.Totals, error) {
	sheet, err := xl.Open(path)
	if err != nil {
		return nil, xl.Totals{}, err
	}
	idx, err := xl.Header(
		sheet, 
		"Order Reference", 
		"Vendor", 
		"Buyer", 
		"Order Deadline", 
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
		d := model.APTransaction{
			DocumentNo: xl.Cell(r, idx, "Order Reference"),
			VendorName: xl.Cell(r, idx, "Vendor"),
			BuyerName: xl.Cell(r, idx, "Buyer"),
			DocumentStatus: xl.Cell(r, idx, "Status"),
			SOCode: xl.NormalizeSO(xl.Cell(r, idx, "Activities")),
		}
		if d.DocumentNo == "" && d.VendorName == "" {
			continue
		}

		row := Row{Line: i + 2}
		fail := func(m string) { row.Errors = append(row.Errors, m) }
		warn := func (m string) {row.Warnings = append(row.Warnings, m)}

		switch {
			case d.DocumentNo == "":
				fail("Order Reference Kosong")
			case seen[d.DocumentNo]:
				fail("Order Reference Duplikat di File")
			default:
				seen[d.DocumentNo] = true
		}

		if d.VendorName == "" {
			fail("Vendor Kosong")
		}
		if d.DocumentStatus == "" {
			fail("Status Kosong")
		}
		if d.VendorName != "" && strings.EqualFold(d.VendorName, d.BuyerName) {
			warn("Vendor dan Buyer Sama")
		}

		var e error 
		if d.OrderDeadline, e = xl.Date(xl.Cell(r, idx, "Order Deadline")); e != nil {
			fail("Order Deadline Tidak Valid")
		}
		d.DocumentTotal, e = xl.Money(xl.Cell(r, idx, "Total"))
		totalOK := e == nil
		switch {
			case !totalOK:
				fail("Total Bukan Angka")
			case d.DocumentTotal.IsNegative() :
				warn("Total Negatif")
			case d.DocumentTotal.LessThan(decimal.NewFromInt(1000)):
				warn("Total Sangat Kecil, Cek Mata uang atau Salah Input")
		}

		var known bool
		if d.PaymentStatus, known = xl.PayStatus(xl.Cell(r, idx, "Source Document")); 
		!known {
			warn ("Source Document bukan Paid atau Not Paid, Status bayar tampil -")
		}

		if d.SOCode == "" {
			warn ("Activities tidak diawali kode SO, baris tetap dihitung di kelompok Tanpa kode SO")
		}
		tot.Row(d.DocumentTotal, totalOK, len(row.Errors) > 0)
		row.Data = d
		out = append(out, row)
	}
	return out, tot, nil
	}