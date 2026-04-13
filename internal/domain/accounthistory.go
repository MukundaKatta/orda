package domain

import (
	"database/sql"
	"fmt"
)

type HistoryAction uint8
type DepositType uint8

const (
	HistoryDebitAction HistoryAction = iota
	HistoryDepositAction
	HistoryCorrectionAction
	HistoryBalanceResetAction
)

const (
	DepositTypeFree DepositType = iota
	DepositTypeCash
)

type AccountHistory struct {
	Base
	TenantID       string `gorm:"size:36;index;not null"`
	Tenant         Tenant `gorm:"foreignKey:TenantID"`
	Amount         int32
	AccountID      sql.NullString `gorm:"size:36;index"`
	Account        Account
	AccountGroupID sql.NullString `gorm:"size:36;index"`
	AccountGroup   AccountGroup
	HistoryAction  HistoryAction  `gorm:"index"`
	DepositType    DepositType
	TransactionID  sql.NullString `gorm:"size:36;index"`
	Transaction    Transaction
	UserID         string         `gorm:"size:36;index"`
	User           User
	Reason         string
}

func (h AccountHistory) ToString() string {
	return fmt.Sprintf(
		"Amount: %d, AccountID: %s, AccountGroupID: %s, HistoryAction: %d, DepositType: %d, TransactionID: %s, UserID: %s",
		h.Amount, h.Account.ID, h.AccountGroup.ID, h.HistoryAction, h.DepositType, h.Transaction.ID, h.User.ID)
}
