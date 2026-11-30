package xl

import "github.com/shopspring/decimal"

type Totals struct {
	File,
	Valid,
	Rejected decimal.Decimal 
}

func SumColoumn(rows [][]string, idx map[string]int, name string) decimal.Decimal {
	sum := decimal.Zero
	for _, row := range rows[1:] {
		if v, err := Money(Cell(row, idx, name)); err == nil {
			sum = sum.Add(v)
		}
	}
	return sum
}

func (t *Totals) Row(v decimal.Decimal, ok, rejected bool) {
	if !ok {
		return
	}

	if rejected {
		t.Rejected = t.Rejected.Add(v)
	} else {
		t.Valid = t.Valid.Add(v)
	}
}

func (t Totals) Matched() bool {
	return t.File.Equal(t.Valid.Add(t.Rejected))
}