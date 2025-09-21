package service

import (
	"errors"
	"testcase-project/dto"
	"testcase-project/model"
	"testcase-project/repository"
)

type ProductService interface {
	GetAll(filter dto.GetAllProductRequest) ([]dto.ProductResponse, int64, error)
	Create(input dto.CreateProductRequest) (dto.ProductResponse, error)
	Update(id uint, input dto.UpdateProductRequest) (dto.ProductResponse, error)
	Delete(id uint) error
}

type productService struct {
	repo repository.ProductRepository
}

func NewProductService(repo repository.ProductRepository) ProductService {
	return &productService{repo}
}

func (s *productService) GetAll(filter dto.GetAllProductRequest) ([]dto.ProductResponse, int64, error) {
	products, total, err := s.repo.GetAll(filter)
	if err != nil {
		return nil, 0, err
	}

	var responses []dto.ProductResponse
	for _, p := range products {
		responses = append(responses, dto.ProductResponse{
			ID:          p.ID,
			Name:        p.Name,
			Description: p.Description,
			Price:       p.Price,
			Category:    p.Category,
			Stock:       p.Stock,
		})
	}

	return responses, total, nil
}

func (s *productService) Create(input dto.CreateProductRequest) (dto.ProductResponse, error) {

	product := model.Product{
		Name:        input.Name,
		Description: input.Description,
		Price:       input.Price,
		Category:    input.Category,
		Stock:       input.Stock,
	}

	newProduct, err := s.repo.Create(product)
	if err != nil {
		return dto.ProductResponse{}, err
	}

	return dto.ProductResponse{
		ID:          newProduct.ID,
		Name:        newProduct.Name,
		Description: newProduct.Description,
		Price:       newProduct.Price,
		Category:    newProduct.Category,
		Stock:       newProduct.Stock,
	}, nil
}

func (s *productService) Update(id uint, input dto.UpdateProductRequest) (dto.ProductResponse, error) {
	existing, err := s.repo.Update(model.Product{
		Name:        input.Name,
		Description: input.Description,
		Price:       input.Price,
		Category:    input.Category,
		Stock:       input.Stock,
	}, id)

	if err != nil {
		return dto.ProductResponse{}, err
	}

	return dto.ProductResponse{
		ID:          existing.ID,
		Name:        existing.Name,
		Description: existing.Description,
		Price:       existing.Price,
		Category:    existing.Category,
		Stock:       existing.Stock,
	}, nil
}

func (s *productService) Delete(id uint) error {
	if id == 0 {
		return errors.New("invalid id")
	}
	return s.repo.Delete(id)
}