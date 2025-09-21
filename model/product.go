package model

import (
	"gorm.io/gorm"
)

type Product struct {
	gorm.Model
	Name        string 	`gorm:"size:150;not null"`
	Description string
	Price       float64   	`gorm:"not null"`
	Stock       int       	`gorm:"default:0"`
	Category 	string 	`gorm:"size:150;not null"`

	// Relations
	CartItems        []CartItem        `gorm:"constraint:OnDelete:CASCADE;"`
	TransactionItems []TransactionItem `gorm:"constraint:OnDelete:CASCADE;"`
}