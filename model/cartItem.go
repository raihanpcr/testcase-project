package model

import "gorm.io/gorm"

type CartItem struct {
	gorm.Model
	CartID    uint `gorm:"not null"`
	ProductID uint `gorm:"not null"`
	Quantity  int  `gorm:"not null;default:1"`

	// Relations
	Cart    Cart    `gorm:"foreignKey:CartID;constraint:OnDelete:CASCADE;"`
	Product Product `gorm:"foreignKey:ProductID;constraint:OnDelete:CASCADE;"`
}