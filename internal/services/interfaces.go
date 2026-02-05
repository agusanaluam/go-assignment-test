package services

import "go-assignment-test/internal/models"

// ProductRepository defines the interface for product data operations
type ProductRepository interface {
	Create(product *models.Product) error
	GetByID(id uint) (*models.Product, error)
	GetPaginated(page, pageSize int) ([]models.Product, int64, error)
	GetFilteredPaginated(filter models.ProductFilter) ([]models.ProductListItem, int64, error)
	Update(product *models.Product) error
	Delete(id uint) error
	Exists(id uint) bool
}

// CategoryRepository defines the interface for category data operations
type CategoryRepository interface {
	Exists(id uint) bool
}
