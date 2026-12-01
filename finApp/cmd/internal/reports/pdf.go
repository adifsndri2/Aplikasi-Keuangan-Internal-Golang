package reports

import (  
	"bytes"  
	"strings"  
	"github.com/go-pdf/fpdf" 
)

func idr(s string) string {
	if s == "" {
		return ""
	}

	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	ip, fp, _ := strings.Cut(s, ".")
	var b []byte
	for i := 0; i < len(ip); i++ {
		if i > 0 && (len(ip)-i)%3 == 0 {
			b = append(b, '.')
		}
		b = append(b, ip[i])
	}
	out := string(b) + "," + fp
	if neg {
		out = "-" + out
	}
	return out
}

func ToPDF(t XTable) ([]byte, error) {
	p := fpdf.New("L", "mm", "A4", "")
	p.SetMargins(10, 10, 10)
	p.SetAutoPageBreak(true, 12)
	tr := p.UnicodeTranslatorFromDescriptor("")
	nNum := len(t.Columns) - t.nLead
	const numW = 27.0
	leadW := (277 - numW*float64(nNum)) / float64(t.nLead)
	width := func(c int) float64 {
		if c < t.nLead {
			return leadW
		}
		return numW
	}

	maxChars := int(leadW / 1.8)
	p.SetHeaderFunc(func() {
		p.SetFont("Helvetica", "B", 13)    
		p.CellFormat(0, 7, tr(t.Title), "", 1, "L", false, 0, "")    
		p.SetFont("Helvetica", "", 9)    
		p.CellFormat(0, 5, tr(t.Label), "", 1, "L", false, 0, "")    
		p.Ln(2)    
		p.SetFont("Helvetica", "B", 8)    
		p.SetFillColor(31, 78, 120)    
		p.SetTextColor(255, 255, 255)    
		for c, h := range t.Columns {
			p.CellFormat(width(c), 7, tr(h), "1", 0, "C", true, 0, "")
		}
		p.Ln(-1)
		p.SetTextColor(0, 0, 0)
	})
	p.AddPage()
	for _, r := range t.Rows {
		style, fill := "", false
		switch r.Style {
			case "group":
				style, fill = "B", true
				p.SetFillColor(221, 235, 247)
			case "total":
				style, fill = "B", true
				p.SetFillColor(255, 242, 204)
			case "sub":
				style = "B"
		}
		p.SetFont("Helvetica", style, 8)

		for c, v := range r.Cells {
			al := "L"
			if c >= t.nLead {
				al, v = "R", idr(v)
			} else if rs := []rune(v); len(rs) > maxChars {
				v = string(rs[:maxChars])
			}
			p.CellFormat(width(c), 6, tr(v), "1", 0, al, fill, 0, "")
		}
		p.Ln(-1)
	}
	p.Ln(3)
	p.SetFont("Helvetica", "", 8)
	for _, n := range t.Notes {
		p.MultiCell(0, 4, tr("- " + n), "", "L", false)
	}
	var buf bytes.Buffer
	if err := p.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}