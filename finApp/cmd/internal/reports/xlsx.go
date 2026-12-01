package reports

import (
	"github.com/shopspring/decimal"
	"github.com/xuri/excelize/v2"
)

func ToXLSX(t XTable) ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()
	const sh = "Laporan"
	f.SetSheetName("Sheet1", sh)
	f.SetCellValue(sh, "A1", t.Title)
	f.SetCellValue(sh, "A2", t.Label)
	head, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Color: "FFFFFF"},
		Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"1F4E78"}}})

	bold, _ := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true},
		NumFmt: 4})

	plain, _ := f.NewStyle(&excelize.Style{NumFmt: 4})
	for c, h := range t.Columns {
		cell, _ := excelize.CoordinatesToCellName(c+1, 4)
		f.SetCellValue(sh, cell, h)
		f.SetCellStyle(sh, cell, cell, head)
	}
	row := 5
	for _, r := range t.Rows {
		for c, v := range r.Cells {
			cell, _ := excelize.CoordinatesToCellName(c+1, row)

			if d, err := decimal.NewFromString(v); err == nil && c >= t.nLead {
				f.SetCellValue(sh, cell, d.InexactFloat64())
			} else if v != "" {
				f.SetCellValue(sh, cell, v)
			}
			st := plain
			if r.Style != "line" {
				st = bold
			}
			f.SetCellStyle(sh, cell, cell, st)
		}
		row++
	}
	row++
	for _, n := range t.Notes {
		cell, _ := excelize.CoordinatesToCellName(1, row)
		f.SetCellValue(sh, cell, n)
		row++
	}
	for c := range t.Columns {
		col, _ := excelize.ColumnNumberToName(c + 1)
		w := 16.0
		if c < t.nLead {
			w = 26
		}
		f.SetColWidth(sh, col, col, w)
	}
	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
