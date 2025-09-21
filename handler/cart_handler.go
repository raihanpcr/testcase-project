package handler

import (
	"fmt"
	"net/http"
	"testcase-project/dto"
	"testcase-project/service"

	"github.com/golang-jwt/jwt/v4"
	"github.com/labstack/echo/v4"
)

type CartHandler struct {
	cartService service.CartService
}

func NewCartHandler(cartService service.CartService) *CartHandler {
	return &CartHandler{cartService}
}

func (h *CartHandler) AddToCart(c echo.Context) error {
	var req dto.AddCartRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}

	// ambil userID dari JWT claims
	token := c.Get("user").(*jwt.Token)
	claims := token.Claims.(jwt.MapClaims)
	userID := uint(claims["user_id"].(float64))

	fmt.Printf("claims: %+v\n", claims)

	cart, err := h.cartService.AddToCart(userID, req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, dto.APIResponse{
		StatusCode: http.StatusOK,
		Success: true,
		Message: "success add to cart",
		Data: cart,
	})

}

func (h *CartHandler) GetCart(c echo.Context) error {
	// ambil user dari JWT claims
	token := c.Get("user").(*jwt.Token)
	claims := token.Claims.(jwt.MapClaims)
	userID := uint(claims["user_id"].(float64))

	// panggil service
	resp, err := h.cartService.GetCart(userID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"success": false,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.APIResponse{
		StatusCode: http.StatusOK,
		Success: true,
		Message: "success get data cart",
		Data: resp,
	})
}