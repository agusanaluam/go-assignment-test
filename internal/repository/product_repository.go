package repository

import (
	"go-assignment-test/internal/models"

	"gorm.io/gorm"
)

// ProductRepository handles database operations for products
type ProductRepository struct {
	db *gorm.DB
}

// NewProductRepository creates a new ProductRepository
func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

// Create creates a new product
func (r *ProductRepository) Create(product *models.Product) error {
	return r.db.Create(product).Error
}

// GetByID retrieves a product by ID with category preloaded
func (r *ProductRepository) GetByID(id uint) (*models.Product, error) {
	var product models.Product
	err := r.db.Preload("Category").First(&product, id).Error
	if err != nil {
		return nil, err
	}
	return &product, nil
}

// GetPaginated retrieves products with pagination
func (r *ProductRepository) GetPaginated(page, pageSize int) ([]models.Product, int64, error) {
	var products []models.Product
	var totalItems int64

	// Count total items
	if err := r.db.Model(&models.Product{}).Count(&totalItems).Error; err != nil {
		return nil, 0, err
	}

	// Calculate offset
	offset := (page - 1) * pageSize

	// Retrieve paginated products with category preloaded
	err := r.db.Preload("Category").
		Order("created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&products).Error

	return products, totalItems, err
}

// GetFilteredPaginated retrieves products with filtering, sorting, and pagination
// Uses optimized query with JOIN instead of Preload to avoid N+1
func (r *ProductRepository) GetFilteredPaginated(filter models.ProductFilter) ([]models.ProductListItem, int64, error) {
	var items []models.ProductListItem
	var totalItems int64

	// Build base query with JOIN for optimization
	query := r.db.Table("products").
		Select("products.id, products.name, products.price, products.category_id, categories.name as category_name, products.stock_quantity, products.is_active").
		Joins("LEFT JOIN categories ON products.category_id = categories.id")

	// Apply filters
	query = r.applyFilters(query, filter)

	// Count total items (before pagination)
	countQuery := r.db.Table("products")
	countQuery = r.applyFilters(countQuery, filter)
	if err := countQuery.Count(&totalItems).Error; err != nil {
		return nil, 0, err
	}

	// Apply sorting
	query = r.applySorting(query, filter.SortBy, filter.SortOrder)

	// Apply pagination
	offset := (filter.Page - 1) * filter.PageSize
	query = query.Offset(offset).Limit(filter.PageSize)

	// Execute query
	if err := query.Scan(&items).Error; err != nil {
		return nil, 0, err
	}

	return items, totalItems, nil
}

// applyFilters applies filter conditions to the query
func (r *ProductRepository) applyFilters(query *gorm.DB, filter models.ProductFilter) *gorm.DB {
	if filter.Name != "" {
		query = query.Where("products.name LIKE ?", "%"+filter.Name+"%")
	}
	if filter.CategoryID != nil {
		query = query.Where("products.category_id = ?", *filter.CategoryID)
	}
	if filter.MinPrice != nil {
		query = query.Where("products.price >= ?", *filter.MinPrice)
	}
	if filter.MaxPrice != nil {
		query = query.Where("products.price <= ?", *filter.MaxPrice)
	}
	if filter.MinStock != nil {
		query = query.Where("products.stock_quantity >= ?", *filter.MinStock)
	}
	if filter.MaxStock != nil {
		query = query.Where("products.stock_quantity <= ?", *filter.MaxStock)
	}
	if filter.IsActive != nil {
		query = query.Where("products.is_active = ?", *filter.IsActive)
	}
	return query
}

// applySorting applies sorting to the query
func (r *ProductRepository) applySorting(query *gorm.DB, sortBy, sortOrder string) *gorm.DB {
	// Validate sort order
	if sortOrder != "asc" && sortOrder != "desc" {
		sortOrder = "asc"
	}

	// Map sort fields to prevent SQL injection
	sortFields := map[string]string{
		"name":           "products.name",
		"price":          "products.price",
		"stock_quantity": "products.stock_quantity",
		"category":       "categories.name",
		"created_at":     "products.created_at",
		"updated_at":     "products.updated_at",
	}

	if field, ok := sortFields[sortBy]; ok {
		query = query.Order(field + " " + sortOrder)
	} else {
		// Default sort
		query = query.Order("products.created_at DESC")
	}

	return query
}

// Update updates a product
func (r *ProductRepository) Update(product *models.Product) error {
	return r.db.Save(product).Error
}

// Delete deletes a product by ID
func (r *ProductRepository) Delete(id uint) error {
	return r.db.Delete(&models.Product{}, id).Error
}

// Exists checks if a product exists by ID
func (r *ProductRepository) Exists(id uint) bool {
	var count int64
	r.db.Model(&models.Product{}).Where("id = ?", id).Count(&count)
	return count > 0
}
