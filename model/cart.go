package model

import (
	"gorm.io/gorm"
)

type Cart struct {
	gorm.Model
	UserID    uint      `gorm:"unique;not null"`

	// Relations
	User      User       `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE;"`
	CartItems []CartItem `gorm:"constraint:OnDelete:CASCADE;"`
}