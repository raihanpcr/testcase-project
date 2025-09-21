package model

import (
	"gorm.io/gorm"
)

type Transaction struct {
	gorm.Model
	UserID    uint      `gorm:"not null"`
	Total     float64   `gorm:"not null"`

	// Relations
	User             User              `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE;"`
	TransactionItems []TransactionItem `gorm:"constraint:OnDelete:CASCADE;"`
}