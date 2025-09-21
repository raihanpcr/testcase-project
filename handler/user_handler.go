package handler

import (
	"net/http"
	"testcase-project/app"
	"testcase-project/dto"
	"testcase-project/service"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
)

type CustomValidator struct {
	Validator *validator.Validate
}

func (cv *CustomValidator) Validate(i interface{}) error {
	return cv.Validator.Struct(i)
}

type UserHandler struct {
	Service service.UserService
}

func NewUserHandler(service service.UserService) *UserHandler{
	return &UserHandler{Service: service}
}

func (h *UserHandler) Register(c echo.Context) error {
	
	var req dto.RegisterRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			StatusCode: http.StatusBadRequest,
			Message: "Invalid Request",
			Error: err.Error(),
		})
	}

	if err := c.Validate(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			StatusCode: http.StatusBadRequest,
			Message: "Invalid Request",
			Error: err.Error(),
		})
	}

	resp, err := h.Service.Register(c.Request().Context(), req)
	if err != nil{
		return errToHTTP(c,err)
	}

	return c.JSON(http.StatusCreated, dto.TemplateRegisterResponse{
		StatusCode: http.StatusCreated,
		Message: "Registration successfully",
		Data: *resp,
	})
}

func (h *UserHandler) Login(c echo.Context) error{

	var req dto.LoginRequest

	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			StatusCode: http.StatusBadRequest,
			Message: "Invalid Request",
			Error: err.Error(),
		})
	}

	if err := c.Validate(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			StatusCode: http.StatusBadRequest,
			Message: "Invalid Request",
			Error: err.Error(),
		})
	}

	resp, err := h.Service.Login(c.Request().Context(), req)
	if err != nil{
		return errToHTTP(c, err)
	}

	return c.JSON(http.StatusOK, dto.TemplateLoginResponse{
		StatusCode: http.StatusOK,
		Message: "Login Success",
		Data: *resp,
	})
}

func (h *UserHandler) GetAllUser(c echo.Context) error {
	users, err := h.Service.GetAllUser()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			StatusCode: http.StatusInternalServerError,
			Message:    "Failed to fetch users",
			Error:      err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.GetAllUserResponse{
		StatusCode: http.StatusOK,
		Message:    "Success",
		Data:       users,
	})
}

// errToHTTP adalah fungsi helper untuk memetakan error dari service
// ke response HTTP dengan status code yang sesuai.
func errToHTTP(c echo.Context, err error) error {
	switch err {
	case app.ErrEmailExist:
		return c.JSON(http.StatusConflict, dto.ErrorResponse{
			StatusCode: http.StatusConflict,
			Message: "Email already exist",
			Error: err.Error(),
		})
	case app.ErrUnauthorized:
		return c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			StatusCode: http.StatusBadRequest,
			Message: "Incorrect email or password",
			Error: err.Error(),
		})
	default:
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			StatusCode: http.StatusInternalServerError,
			Message: "Internal error",
			Error: err.Error(),})
	}
}