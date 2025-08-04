package models

import (
	"gorm.io/gorm"
)

// Account represents a bank account in the system
// swagger:model
type Account struct {
	gorm.Model
	AccountID string `gorm:"unique;not null" json:"account_id"`
	Balance   float64 `gorm:"not null" json:"balance"`
}

// Transaction represents a transfer between two accounts
// swagger:model
type Transaction struct {
	gorm.Model
	SourceAccountID      string  `gorm:"not null" json:"source_account_id"`
	DestinationAccountID string  `gorm:"not null" json:"destination_account_id"`
	Amount               float64 `gorm:"not null" json:"amount"`
}
