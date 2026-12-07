package xl


import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"github.com/xuri/excelize/v2"
)

func Open(path string) ([][]string, error) {
	f, err := excelize.OpenFile(path)
	if err != nil {
		return nil, errors.New("file excel tidak bisa dibuka")
	}
	defer f.Close()
	names := f.GetSheetList()
	if len(names) == 0 {
		return nil, errors.New("file excel tidak memiliki sheet")
	}
	rows, err := f.GetRows(names[0], excelize.Options{RawCellValue: true})
	if err != nil {
		return nil, err
	}
	if len(rows) < 2 {
		return nil, errors.New("file excel tidak memiliki baris data")
	}
	if len(rows) > 20001 {
		return nil, errors.New("maksumun 20.000 barus data per file")
	}
	return rows, nil
}

func Header(rows [][]string, required ...string) (map[string]int, error) {
	idx := map[string]int{}
	for i, h := range rows[0] {
		idx[strings.ToLower(strings.TrimSpace(h))] = i
	}

	var missing []string
	for _, n := range required {
		key := strings.ToLower(strings.TrimSpace(n))
		if _, ok := idx[key]; !ok {
			missing = append(missing, n)
		}
	}

	if len(missing) > 0 {
		return nil, fmt.Errorf("header tidak lengkap, kolom yang hilang: %s", strings.Join(missing, ", "))
	}

	return idx, nil
}

func Cell(row []string, idx map[string]int, name string) string {
	i, ok := idx[strings.ToLower(name)]
	if !ok || i >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[i])
}

func Money(s string) (decimal.Decimal, error) {
	s = strings.NewReplacer("Rp", "", " ", "").Replace(s)
	if s == "" {
		return decimal.Zero, errors.New("kosong")
	}
	return decimal.NewFromString(s)
}

var layouts = []string{"2006-01-02", "2006-01-02 15:04:05", "2006-0102T15:04:05Z",  "02/01/2006", "02/01/2006 15:04:05"} 

func Date(s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, errors.New("kosong")
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		t, err := excelize.ExcelDateToTime(f, false)
		if err != nil {
			return time.Time{}, err
		}
		return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC), nil
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC), nil
		}
	}
	return time.Time{}, errors.New("format tanggal tidak dikenal")
}

func FmDate (t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02")
}

func Template (headers, sample []string) ([] byte, error) {
	f := excelize.NewFile()
	defer f.Close()
	for i, h := range headers {
		a, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue("Sheet1", a, h)
	}
	for i, s := range sample {
		a, _ := excelize.CoordinatesToCellName(i+1, 2)
		f.SetCellValue("Sheet1", a, s)
	}
	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}