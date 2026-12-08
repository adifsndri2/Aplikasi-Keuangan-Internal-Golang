package reports

import (
	"testing"

	"github.com/shopspring/decimal"
)

func TestGroupBySOIncludesTransactionsWithoutSO(t *testing.T) {
	groups := groupBySO(
		[]Line{
			{SO: "", Amount: decimal.NewFromInt(100)},
			{SO: "SO001", Amount: decimal.NewFromInt(200)},
		},
		[]Line{
			{SO: " ", Amount: decimal.NewFromInt(25)},
			{SO: "SO001", Amount: decimal.NewFromInt(50)},
		},
	)

	if len(groups) != 2 {
		t.Fatalf("got %d groups, want 2", len(groups))
	}

	var missingSO *SOGroup
	for i := range groups {
		if groups[i].SO == "" {
			missingSO = &groups[i]
			break
		}
	}
	if missingSO == nil {
		t.Fatal("missing-SO group was not included")
	}
	if got := missingSO.TotalIn.String(); got != "100" {
		t.Errorf("missing-SO income = %s, want 100", got)
	}
	if got := missingSO.TotalOut.String(); got != "25" {
		t.Errorf("missing-SO expense = %s, want 25", got)
	}
	if got := missingSO.Diff.String(); got != "75" {
		t.Errorf("missing-SO difference = %s, want 75", got)
	}
	if got := soLabel(missingSO.SO); got != "Tanpa kode SO" {
		t.Errorf("missing-SO label = %q, want %q", got, "Tanpa kode SO")
	}
}
