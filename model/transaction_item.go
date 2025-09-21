package model

type TransactionItem struct {
	ID            uint    `gorm:"primaryKey"`
	TransactionID uint    `gorm:"not null"`
	ProductID     uint    `gorm:"not null"`
	Quantity      int     `gorm:"not null"`
	Price         float64 `gorm:"not null"` // harga saat transaksi

	// Relations
	Transaction Transaction `gorm:"foreignKey:TransactionID;constraint:OnDelete:CASCADE;"`
	Product     Product     `gorm:"foreignKey:ProductID;constraint:OnDelete:CASCADE;"`
}