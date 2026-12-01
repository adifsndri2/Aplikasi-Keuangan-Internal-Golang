package reports

import (
	"github.com/shopspring/decimal"
)

type Params struct {
	From           string          `json:"from"`
	To             string          `json:"to"`
	OpeningBalance decimal.Decimal `json:"opening_balance"`
}

type Line struct {
	SO     string          `json:"so"`
	Doc    string          `json:"doc"`
	Party  string          `json:"party"`
	Date   string          `json:"date"`
	Period string          `json:"period"`
	Status string          `json:"status"` //Paid | Unpaid | Kosong
	Amount decimal.Decimal `json:"amount"`
}

type SOGroup struct {
	SO       string          `json:"so"`
	Income   []Line          `json:"income"`
	Expense  []Line          `json:"expense"`
	TotalIn  decimal.Decimal `json:"total_in"`
	TotalOut decimal.Decimal `json:"total_out"`
	Diff     decimal.Decimal `json:"diff"`
}

type MouthBlock struct {
	Period  string          `json:"period"`
	Opening decimal.Decimal `json:"opening"`
	In      decimal.Decimal `json:"in"`
	Out     decimal.Decimal `json:"out"`
	Diff    decimal.Decimal `json:"diff"`
	Closing decimal.Decimal `json:"closing"`
	SOs     []SOGroup       `json:"sos"` // rincian yang di-expand di UI
}

type Summary struct {
	TotalIn  decimal.Decimal `json:"total_in"`
	TotalOut decimal.Decimal `json:"total_out"`
	Diff     decimal.Decimal `json:"diff"`
}

type Result struct {
	Type     string           `json:"type"`
	Title    string           `json:"title"`
	Label    string           `json:"label"`
	Columns  []string         `json:"columns,omitempty"`
	Rows     []map[string]any `json:"rows,omitempty"`
	Summary  Summary          `json:"summary"`
	Opening  decimal.Decimal  `json:"opening"`
	Closing  decimal.Decimal  `json:"closing"`
	Groups   []SOGroup        `json:"groups"` //:Laba Rugi
	Months   []MouthBlock     `json:"months"` //Forecasting &Arus Kas
	Notes    []string         `json:"notes"`
	Warnings []string         `json:"warnings"`
}

type Table = Result
