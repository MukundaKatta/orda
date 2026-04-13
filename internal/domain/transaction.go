package domain

import (
	"database/sql"
)

type PaymentOption uint8

const (
	PaymentOptionCash PaymentOption = iota
	PaymentOptionAccount
	PaymentOptionFree
	PaymentOptionSponsor
)

type Transaction struct {
	Base
	TenantID      string            `gorm:"size:36;index;not null"`
	Tenant        Tenant            `gorm:"foreignKey:TenantID"`
	Items         []TransactionItem `gorm:"constraint:OnDelete:CASCADE"`
	PaymentOption PaymentOption     `gorm:"index"`
	Total         int32
	TotalCredit   int32
	UserID        string         `gorm:"size:36;index"`
	User          User           `gorm:"foreignKey:UserID"`
	AccountID     sql.NullString `gorm:"size:36;index"`
	Account       Account        `gorm:"foreignKey:AccountID"`
	ViewID        string         `gorm:"size:36;index"`
	View          View           `gorm:"foreignKey:ViewID"`
}

type TransactionItem struct {
	TransactionID string  `gorm:"primaryKey;index;size:36"`
	ProductID     string  `gorm:"primaryKey;index;size:36"`
	Product       Product `gorm:"foreignKey:ProductID"`
	Qty           int8
	Price         int32
}
