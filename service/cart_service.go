package service

import (
	"errors"
	"testcase-project/dto"
	"testcase-project/model"
	"testcase-project/repository"

	"gorm.io/gorm"
)

type CartService interface {
	AddToCart(userID uint, req dto.AddCartRequest) ([]dto.CartItemResponse, error)
	GetCart(userID uint) (dto.CartProductResponse, error)
}

type cartService struct {
	cartRepo repository.CartRepository
}

func NewCartService(cartRepo repository.CartRepository) CartService {
	return &cartService{cartRepo}
}

func (s *cartService) AddToCart(userID uint, req dto.AddCartRequest) ([]dto.CartItemResponse, error) {
	var responses []dto.CartItemResponse

	// cek apakah user sudah punya cart
	cart, err := s.cartRepo.GetCartByUserID(userID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return responses, err
	}

	// kalau belum ada cart buat baru
	if cart.ID == 0 {
		cart, err = s.cartRepo.CreateCart(model.Cart{UserID: userID})
		if err != nil {
			return responses, err
		}
	}

	// map request ke model.CartItem
	var items []model.CartItem
	for _, p := range req.Products {
		items = append(items, model.CartItem{
			ProductID: p.ProductID,
			Quantity:  p.Quantity,
		})
	}

	// simpan item ke DB
	if err := s.cartRepo.AddItems(cart.ID, items); err != nil {
		return responses, err
	}

	// mapping hasil input ke DTO response
	for _, item := range items {
		responses = append(responses, dto.CartItemResponse{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
		})
	}

	return responses, nil
}

func (s *cartService) GetCart(userID uint) (dto.CartProductResponse, error) {
	var resp dto.CartProductResponse

	cart, err := s.cartRepo.GetCartByUserID(userID)
	if err != nil {
		return resp, err
	}

	resp = dto.CartProductResponse{
		ID:     cart.ID,
		UserID: cart.UserID,
	}

	for _, item := range cart.CartItems {
		resultPrice := float64(item.Quantity) * item.Product.Price
		resp.Items = append(resp.Items, dto.CartItemProductResponse{
			ID:        item.ID,
			ProductID: item.ProductID,
			Product:   item.Product.Name,
			Price:     resultPrice,
			Quantity:  item.Quantity,
		})
	}

	return resp, nil
}

