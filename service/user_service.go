package service

import (
	"context"
	"errors"
	"os"
	"testcase-project/app"
	"testcase-project/dto"
	"testcase-project/model"
	"testcase-project/repository"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"golang.org/x/crypto/bcrypt"
)

type UserService interface {
	Register(ctx context.Context, req dto.RegisterRequest) (*dto.RegisterResponse, error)
	Login(ctx context.Context, req dto.LoginRequest) (*dto.AuthResponse, error)
	GetAllUser() ([]dto.GetAllUser, error)
}

type userService struct {
	repo repository.UserRepository
	hasher app.PasswordHasher
}

func NewUserService(r repository.UserRepository, h app.PasswordHasher) UserService {
	return &userService{repo: r, hasher: h}
}

func (s *userService) Register(ctx context.Context, req dto.RegisterRequest) (*dto.RegisterResponse, error){

	// Check email already exist
	_, err := s.repo.GetByEmail(req.Email)
	if err == nil {
		return nil, app.ErrEmailExist
	}

	// Hash Password
	hashedPassword, err := s.hasher.Hash(req.Password)
	if err != nil {
		return nil, err
	}

	if req.Role == "" {
		req.Role = "customer"
	}

	user := model.User{
		Name: req.Name,
		Email: req.Email,
		Password: hashedPassword,
		Role: req.Role,
	}

	createdUser, err := s.repo.Create(user)
	if err != nil {
		return nil, err
	}

	return &dto.RegisterResponse{
		ID: createdUser.ID,
		Name: createdUser.Name,
		Email: createdUser.Email,
		Role: createdUser.Role,
	},nil
}

func (s *userService) Login(ctx context.Context, req dto.LoginRequest) (*dto.AuthResponse, error){
	user, err := s.repo.GetByEmail(req.Email)
	if err != nil {
		return nil, app.ErrUnauthorized
	}

	if !s.hasher.Check(req.Password, user.Password) {
		return nil, app.ErrUnauthorized
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil{
		return nil, errors.New("failed compare password")
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"email": user.Email,
		"role": user.Role,
		"exp": time.Now().Add(time.Hour * 2).Unix(),
	})

	secret := os.Getenv("JWT_SECRET")
	tokenString, err := token.SignedString([]byte(secret))
	if err != nil{
		return nil, errors.New("failed generate token")
	}

	return &dto.AuthResponse{
		ID: user.ID,
		Name: user.Name,
		Email: user.Email,
		Token: tokenString,
	}, nil
}

func (s *userService) GetAllUser() ([]dto.GetAllUser, error){

	var users []model.User

	// 1. Ambil data dari repository
	users, err := s.repo.GetAll()
	if err != nil {
		return nil, err
	}

	// 2. Mapping ke DTO (tanpa password)
	result := make([]dto.GetAllUser, 0, len(users))
	for _, u := range users {
		result = append(result, dto.GetAllUser{
			ID:    u.ID,
			Name:  u.Name,
			Email: u.Email,
			Role:  u.Role,
		})
	}

	return result, nil
}