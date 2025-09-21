package dto

type RegisterResponse struct {
	ID    uint   `json:"id" validate:"required" example:"1"`
	Name  string `json:"name" validate:"required" example:"John Doe"`
	Email string `json:"email" validate:"required,email" example:"john.doe@example.com"`
	Role  string `json:"role" validate:"required,role" example:"customer"`
}

type AuthResponse struct {
	ID    uint   `json:"id,omitempty" example:"1"`                       // ID pengguna, hanya disertakan jika ada (saat Register).
	Name  string `json:"name,omitempty" example:"John Doe"`              // Nama pengguna, hanya disertakan jika ada (saat Register).
	Email string `json:"email,omitempty" example:"john.doe@example.com"` // Alamat email pengguna.
	Role  string `json:"role,omitempty" example:"pembeli"`
	Token string `json:"token,omitempty" example:"eyJhbGciOiJIUzI1Ni..."` // Token JWT, hanya disertakan jika ada (saat Login atau Register jika langsung login).
}

type GetAllUser struct {
	ID    uint   `json:"id" validate:"required" example:"1"`
	Name  string `json:"name" validate:"required" example:"John Doe"`
	Email string `json:"email" validate:"required,email" example:"john.doe@example.com"`
	Role  string `json:"role" validate:"required,role" example:"customer"`
}

type GetAllUserResponse struct {
	StatusCode int          `json:"status_code"`
	Message    string       `json:"message"`
	Data       []GetAllUser `json:"data"`
}

type TemplateRegisterResponse struct {
	StatusCode int              `json:"status_code" validate:"required" example:"201"`
	Message    string           `json:"message" validate:"required" example:"Create user success"`
	Data       RegisterResponse `json:"data"`
}

type TemplateLoginResponse struct {
	StatusCode int          `json:"status_code" validate:"required" example:"201"`
	Message    string       `json:"message" validate:"required" example:"Create user success"`
	Data       AuthResponse `json:"data"`
}