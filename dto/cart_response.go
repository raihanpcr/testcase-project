package dto

type CartItemResponse struct {
	ProductID uint   `json:"product_id"`
	Quantity  int    `json:"quantity"`
	Product   string `json:"product_name,omitempty"`
}

type CartResponse struct {
	UserID uint               `json:"user_id"`
	Items  []CartItemResponse `json:"items"`
}

type CartItemProductResponse struct {
	ID        uint    `json:"id"`
	ProductID uint    `json:"product_id"`
	Product   string  `json:"product_name"`
	Price     float64 `json:"price"` // pake float64 biar sama kaya model
	Quantity  int     `json:"quantity"`
}

type CartProductResponse struct {
	ID     uint                      `json:"id"`
	UserID uint                      `json:"user_id"`
	Items  []CartItemProductResponse `json:"items"`
}