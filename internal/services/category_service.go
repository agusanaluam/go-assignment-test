package services

import (
	"go-assignment-test/internal/models"
	"go-assignment-test/internal/repository"

	"gorm.io/gorm"
)

// CategoryService handles business logic for categories
type CategoryService struct {
	categoryRepo *repository.CategoryRepository
}

// NewCategoryService creates a new CategoryService
func NewCategoryService(categoryRepo *repository.CategoryRepository) *CategoryService {
	return &CategoryService{categoryRepo: categoryRepo}
}

// Create creates a new category
func (s *CategoryService) Create(req *models.CreateCategoryRequest) (*models.CategoryResponse, error) {
	category := &models.Category{
		Name:        req.Name,
		Description: req.Description,
	}

	if err := s.categoryRepo.Create(category); err != nil {
		return nil, err
	}

	response := category.ToResponse()
	return &response, nil
}

// GetByID retrieves a category by ID
func (s *CategoryService) GetByID(id uint) (*models.CategoryResponse, error) {
	category, err := s.categoryRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	response := category.ToResponse()
	return &response, nil
}

// GetAll retrieves all categories
func (s *CategoryService) GetAll() ([]models.CategoryResponse, error) {
	categories, err := s.categoryRepo.GetAll()
	if err != nil {
		return nil, err
	}

	responses := make([]models.CategoryResponse, 0, len(categories))
	for _, cat := range categories {
		responses = append(responses, cat.ToResponse())
	}

	return responses, nil
}

// Exists checks if a category exists
func (s *CategoryService) Exists(id uint) bool {
	return s.categoryRepo.Exists(id)
}

// IsNotFound checks if error is record not found
func IsNotFound(err error) bool {
	return err == gorm.ErrRecordNotFound
}
