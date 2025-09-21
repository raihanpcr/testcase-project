package repository

import (
	"testcase-project/dto"
	"testcase-project/model"

	"gorm.io/gorm"
)

type ProductRepository interface {
	GetAll(filter dto.GetAllProductRequest) ([]model.Product, int64, error)
	Create(product model.Product) (model.Product, error)
	Delete(id uint) error
	Update(product model.Product, id uint) (model.Product, error)
}

type productRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) ProductRepository {
	return &productRepository{db}
}

func (r *productRepository) GetAll(filter dto.GetAllProductRequest) ([]model.Product, int64, error) {
	var products []model.Product
	var total int64

	query := r.db.Model(&model.Product{})

	// filter kategori
	if filter.Category != "" {
		query = query.Where("category = ?", filter.Category)
	}

	// filter nama (search)
	if filter.Name != "" {
		query = query.Where("name ILIKE ?", "%"+filter.Name+"%") // PostgreSQL
		// query = query.Where("name LIKE ?", "%"+filter.Name+"%") // MySQL
	}

	// hitung total data sebelum pagination
	query.Count(&total)

	// pagination
	limit := filter.Limit
	if limit == 0 {
		limit = 10
	}
	page := filter.Page
	if page == 0 {
		page = 1
	}
	offset := (page - 1) * limit

	err := query.Offset(offset).Limit(limit).Find(&products).Error
	if err != nil {
		return nil, 0, err
	}

	return products, total, nil

}

func (r *productRepository) Create(product model.Product) (model.Product, error){
	err := r.db.Create(&product).Error
	return product, err
}

func (r *productRepository) Delete(id uint) error {
	err := r.db.Where("id = ?", id).Delete(&model.Product{}).Error
	if err != nil {
		return err
	}
	return r.db.Delete(&model.Product{}, id).Error
}

func (r *productRepository) Update(product model.Product, id uint) (model.Product, error) {
	var b model.Product
	if err := r.db.First(&b, id).Error; err != nil {
		return b, err
	}

	b.Name = product.Name
	b.Description = product.Description
	b.Price = product.Price
	b.Category = product.Category
	b.Stock = product.Stock
	
	if err := r.db.Save(&b).Error; err != nil {
		return b, err
	}

	return b, nil
}