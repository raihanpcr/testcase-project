package dto

type AddCartItem struct {
	ProductID uint `json:"id"`
	Quantity  int  `json:"quantity"`
}

type AddCartRequest struct {
	Products []AddCartItem `json:"products"`
}