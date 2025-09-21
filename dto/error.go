package dto

type ErrorResponse struct {
	StatusCode int    `json:"status_code" validate:"required" example:"401"`
	Message    string `json:"message" validate:"required" example:"401"`
	Error      string `json:"error" example:"Pesan kesalahan yang deskriptif"` // Pesan error yang menjelaskan masalah.
}