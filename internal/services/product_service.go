package services

import (
	"errors"
	"math"

	"go-assignment-test/internal/models"
	"go-assignment-test/internal/repository"
)

var (
	ErrCategoryNotFound = errors.New("category not found")
	ErrProductNotFound  = errors.New("product not found")
)

// ProductService handles business logic for products
type ProductService struct {
	productRepo  *repository.ProductRepository
	categoryRepo *repository.CategoryRepository
}

// NewProductService creates a new ProductService
func NewProductService(productRepo *repository.ProductRepository, categoryRepo *repository.CategoryRepository) *ProductService {
	return &ProductService{
		productRepo:  productRepo,
		categoryRepo: categoryRepo,
	}
}

// Create creates a new product
func (s *ProductService) Create(req *models.CreateProductRequest) (*models.ProductResponse, error) {
	// Validate category exists
	if !s.categoryRepo.Exists(req.CategoryID) {
		return nil, ErrCategoryNotFound
	}

	// Set default value for is_active if not provided
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	product := &models.Product{
		Name:          req.Name,
		Description:   req.Description,
		Price:         req.Price,
		CategoryID:    req.CategoryID,
		StockQuantity: req.StockQuantity,
		IsActive:      isActive,
	}

	if err := s.productRepo.Create(product); err != nil {
		return nil, err
	}

	// Reload with category
	product, _ = s.productRepo.GetByID(product.ID)

	response := product.ToResponse()
	return &response, nil
}

// GetByID retrieves a product by ID
func (s *ProductService) GetByID(id uint) (*models.ProductResponse, error) {
	product, err := s.productRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	response := product.ToResponse()
	return &response, nil
}

// GetAll retrieves products with pagination, filtering, and sorting
func (s *ProductService) GetAll(filter models.ProductFilter) (interface{}, error) {
	// Normalize pagination parameters
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PageSize < 1 {
		filter.PageSize = 10
	}
	if filter.PageSize > 100 {
		filter.PageSize = 100
	}

	// Check if any filter is applied
	hasFilters := filter.Name != "" || filter.CategoryID != nil ||
		filter.MinPrice != nil || filter.MaxPrice != nil ||
		filter.MinStock != nil || filter.MaxStock != nil ||
		filter.IsActive != nil || filter.SortBy != ""

	if hasFilters {
		return s.getFilteredProducts(filter)
	}

	return s.getPaginatedProducts(filter.Page, filter.PageSize)
}

// getFilteredProducts returns filtered and sorted products
func (s *ProductService) getFilteredProducts(filter models.ProductFilter) (*models.PaginatedProductList, error) {
	items, totalItems, err := s.productRepo.GetFilteredPaginated(filter)
	if err != nil {
		return nil, err
	}

	if items == nil {
		items = []models.ProductListItem{}
	}

	totalPages := int(math.Ceil(float64(totalItems) / float64(filter.PageSize)))

	return &models.PaginatedProductList{
		Data:       items,
		Page:       filter.Page,
		PageSize:   filter.PageSize,
		TotalItems: totalItems,
		TotalPages: totalPages,
		Filters: models.AppliedFilters{
			Name:       filter.Name,
			CategoryID: filter.CategoryID,
			MinPrice:   filter.MinPrice,
			MaxPrice:   filter.MaxPrice,
			MinStock:   filter.MinStock,
			MaxStock:   filter.MaxStock,
			IsActive:   filter.IsActive,
			SortBy:     filter.SortBy,
			SortOrder:  filter.SortOrder,
		},
	}, nil
}

// getPaginatedProducts returns paginated products without filters
func (s *ProductService) getPaginatedProducts(page, pageSize int) (*models.PaginatedProductsResponse, error) {
	products, totalItems, err := s.productRepo.GetPaginated(page, pageSize)
	if err != nil {
		return nil, err
	}

	responses := make([]models.ProductResponse, 0, len(products))
	for _, p := range products {
		responses = append(responses, p.ToResponse())
	}

	totalPages := int(math.Ceil(float64(totalItems) / float64(pageSize)))

	return &models.PaginatedProductsResponse{
		Data:       responses,
		Page:       page,
		PageSize:   pageSize,
		TotalItems: totalItems,
		TotalPages: totalPages,
	}, nil
}

// Update updates an existing product
func (s *ProductService) Update(id uint, req *models.UpdateProductRequest) (*models.ProductResponse, error) {
	product, err := s.productRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// Update only provided fields
	if req.Name != nil {
		product.Name = *req.Name
	}
	if req.Description != nil {
		product.Description = *req.Description
	}
	if req.Price != nil {
		product.Price = *req.Price
	}
	if req.CategoryID != nil {
		// Validate category exists
		if !s.categoryRepo.Exists(*req.CategoryID) {
			return nil, ErrCategoryNotFound
		}
		product.CategoryID = *req.CategoryID
	}
	if req.StockQuantity != nil {
		product.StockQuantity = *req.StockQuantity
	}
	if req.IsActive != nil {
		product.IsActive = *req.IsActive
	}

	if err := s.productRepo.Update(product); err != nil {
		return nil, err
	}

	// Reload with category
	product, _ = s.productRepo.GetByID(product.ID)

	response := product.ToResponse()
	return &response, nil
}

// Delete deletes a product by ID
func (s *ProductService) Delete(id uint) error {
	if !s.productRepo.Exists(id) {
		return ErrProductNotFound
	}

	return s.productRepo.Delete(id)
}

// Exists checks if a product exists
func (s *ProductService) Exists(id uint) bool {
	return s.productRepo.Exists(id)
}
