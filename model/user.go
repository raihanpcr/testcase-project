package model

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Name     string `gorm:"size:100;not null"`
	Email    string `gorm:"size:100;unique;not null"`
	Password string `gorm:"not null"`
	Role     string `gorm:"size:20;not null;default:customer"`

	Transactions []Transaction `gorm:"constraint:OnDelete:CASCADE;"`
}