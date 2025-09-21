package handler

import (
	"net/http"
	"strconv"
	"testcase-project/dto"
	"testcase-project/service"

	"github.com/golang-jwt/jwt/v4"
	"github.com/labstack/echo/v4"
)

type ProductHandler struct {
	service service.ProductService
}

func NewProductHandler(s service.ProductService) *ProductHandler {
	return &ProductHandler{s}
}


func (h *ProductHandler) GetAll(c echo.Context) error {
	// ambil query param
	category := c.QueryParam("category")
	name := c.QueryParam("name")
	page, _ := strconv.Atoi(c.QueryParam("page"))
	limit, _ := strconv.Atoi(c.QueryParam("limit"))

	// isi DTO request
	filter := dto.GetAllProductRequest{
		Category: category,
		Name:     name,
		Page:     page,
		Limit:    limit,
	}

	products, total, err := h.service.GetAll(filter)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			StatusCode: http.StatusInternalServerError,
			Message: "Interna server error",
			Error: err.Error(),
		})
	}

	// hitung total halaman
	if filter.Limit == 0 {
		filter.Limit = 10
	}
	totalPages := (int(total) + filter.Limit - 1) / filter.Limit

	return c.JSON(http.StatusOK, dto.APIResponse{
		StatusCode: http.StatusOK,
		Success: true,
		Message: "Success get product",
		Data: dto.PaginatedResponse{
			Data: products,
			Total: total,
			Page: filter.Page,
			Limit: filter.Limit,
			TotalPages: totalPages,
		},
	})
}

// CREATE
func (h *ProductHandler) Create(c echo.Context) error {

	userToken := c.Get("user").(*jwt.Token)
	claims := userToken.Claims.(jwt.MapClaims)
	role := claims["role"].(string)

	if role != "admin" {
		return c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			StatusCode: http.StatusUnauthorized,
			Message: "Failed",
			Error: "You are not allowed to access this resource",
		})
	}

	var req dto.CreateProductRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.APIResponse{
			Success: false,
			Message: "invalid request",
		})
	}

	product, err := h.service.Create(req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.APIResponse{
			Success: false,
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusCreated, dto.APIResponse{
		StatusCode: http.StatusCreated,
		Success: true,
		Message: "product created successfully",
		Data:    product,
	})
}

// UPDATE
func (h *ProductHandler) Update(c echo.Context) error {

	userToken := c.Get("user").(*jwt.Token)
	claims := userToken.Claims.(jwt.MapClaims)
	role := claims["role"].(string)

	if role != "admin" {
		return c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			StatusCode: http.StatusUnauthorized,
			Message: "Failed",
			Error: "You are not allowed to access this resource",
		})
	}

	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.APIResponse{
			Success: false,
			Message: "invalid product id",
		})
	}

	var req dto.UpdateProductRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.APIResponse{
			Success: false,
			Message: "invalid request",
		})
	}

	updated, err := h.service.Update(uint(id), req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.APIResponse{
			Success: false,
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.APIResponse{
		Success: true,
		Message: "product updated successfully",
		Data:    updated,
	})
}

// DELETE
func (h *ProductHandler) Delete(c echo.Context) error {

	userToken := c.Get("user").(*jwt.Token)
	claims := userToken.Claims.(jwt.MapClaims)
	role := claims["role"].(string)

	if role != "admin" {
		return c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			StatusCode: http.StatusUnauthorized,
			Message: "Failed",
			Error: "You are not allowed to access this resource",
		})
	}
	
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.APIResponse{
			Success: false,
			Message: "invalid product id",
		})
	}

	err = h.service.Delete(uint(id))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.APIResponse{
			Success: false,
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.APIResponse{
		StatusCode: http.StatusNoContent,
		Success: true,
		Message: "product deleted successfully",
	})
}