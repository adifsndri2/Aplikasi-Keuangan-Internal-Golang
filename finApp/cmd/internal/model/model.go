package model

import (
	"time"

	"github.com/shopspring/decimal"
)

type User struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Email        string    `gorm:"size:120;uniqueIndex;not null" json:"email"`
	Name         string    `gorm:"size:100" json:"name"`
	PasswordHash string    `gorm:"size:100;not null" json:"-"`
	Role         string    `gorm:"size:20;not null;default:PURCHASING" json:"role"` // ADMIN | PURCHASING | ACCOUNTING
	IsActive     bool      `gorm:"not null;default:true" json:"is_active"`
	CreatedAt    time.Time `json:"-"`
}

type ImportBatch struct {
	ID        uint   `gorm:"primaryKey"`
	Module    string `gorm:"size:2"` //AP | AR
	FileName  string `gorm:"size:200"`
	Status    string `gorm:"size:12"` //preview atau commited
	RowCount  int
	UpdatedBy uint
	CreatedAt time.Time
}

type ARTransaction struct {
	ID             uint            `gorm:"primaryKey" json:"id"`
	DocumentNo     string          `gorm:"size:50;uniqueIndex;not null" json:"document_no"`
	SOCode         string          `gorm:"column:so_code;size:30;index" json:"so_code"`
	PartnerName    string          `gorm:"size:150" json:"partner_name"`
	SalesName      string          `gorm:"size:100;index" json:"sales_name"`
	CreationDate   time.Time       `gorm:"type:date;index" json:"creation_date"`
	DocumentStatus string          `gorm:"size:40" json:"document_status"`
	PaymentStatus  string          `gorm:"size:10" json:"payment_status"` //paid || not paid || Kosong
	TotalAmount    decimal.Decimal `gorm:"type:numeric(18,2)" json:"total_amount"`
	ImportBatchID  uint            `json:"-"`
	CreatedAt      time.Time       `json:"-"`
	UpdatedAt      time.Time       `json:"-"`
}

type APTransaction struct {
	ID             uint            `gorm:"primaryKey" json:"id"`
	DocumentNo     string          `gorm:"size:50;uniqueIndex;not null" json:"document_no"`
	SOCode         string          `gorm:"column:so_code;size:30;index" json:"so_code"`
	VendorName     string          `gorm:"size:150" json:"vendor_name"`
	BuyerName      string          `gorm:"size:100" json:"buyer_name"`
	OrderDeadline  time.Time       `gorm:"type:date;index" json:"order_deadline"`
	DocumentStatus string          `gorm:"size:40" json:"document_status"`
	PaymentStatus  string          `gorm:"size:10" json:"payment_status"` //paid || not paid || Kosong
	DocumentTotal  decimal.Decimal `gorm:"type:decimal(18,2)" json:"document_total"`
	ImportBatchID  uint            `json:"-"`
	CreatedAt      time.Time       `json:"-"`
	UpdatedAt      time.Time       `json:"-"`
}

type Report struct {
	ID        uint   `gorm:"primaryKey"`
	Type      string `gorm:"size:20;index"` //forecasting | profit-loss | cash-flow
	Params    string `gorm:"type:text"`     //JSON dari reports.Params
	Result    string `gorm:"type:text"`     //JSON dari reports.Table
	CreatedBy uint
	CreatedAt time.Time
}
