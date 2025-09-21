package repository

import (
	"testcase-project/model"

	"gorm.io/gorm"
)

type CartRepository interface {
	GetCartByUserID(userID uint) (model.Cart, error)
	CreateCart(cart model.Cart) (model.Cart, error)
	AddItems(cartID uint, items []model.CartItem) error
}

type cartRepository struct {
	db *gorm.DB
}

func NewCartRepository(db *gorm.DB) CartRepository {
	return &cartRepository{db}
}

func (r *cartRepository) GetCartByUserID(userID uint) (model.Cart, error) {
	var cart model.Cart
	err := r.db.Preload("CartItems.Product").Where("user_id = ?", userID).First(&cart).Error
	return cart, err
}

func (r *cartRepository) CreateCart(cart model.Cart) (model.Cart, error) {
	err := r.db.Create(&cart).Error
	return cart, err
}

func (r *cartRepository) AddItems(cartID uint, items []model.CartItem) error {
	for _, item := range items {
		item.CartID = cartID
		if err := r.db.Create(&item).Error; err != nil {
			return err
		}
	}
	return nil
}