package models

import "time"

// Product represents a product in the system
type Product struct {
	ID            uint      `json:"id" gorm:"primaryKey"`
	Name          string    `json:"name" gorm:"size:200;not null"`
	Description   string    `json:"description" gorm:"size:1000"`
	Price         float64   `json:"price" gorm:"not null"`
	CategoryID    uint      `json:"category_id" gorm:"not null"`
	StockQuantity int       `json:"stock_quantity" gorm:"default:0"`
	IsActive      bool      `json:"is_active" gorm:"default:true"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	Category      *Category `json:"category,omitempty" gorm:"foreignKey:CategoryID"`
}

// CreateProductRequest represents the request body for creating a product
type CreateProductRequest struct {
	Name          string  `json:"name" binding:"required,min=1,max=200"`
	Description   string  `json:"description" binding:"max=1000"`
	Price         float64 `json:"price" binding:"required,gt=0"`
	CategoryID    uint    `json:"category_id" binding:"required,gt=0"`
	StockQuantity int     `json:"stock_quantity" binding:"gte=0"`
	IsActive      *bool   `json:"is_active"`
}

// UpdateProductRequest represents the request body for updating a product
type UpdateProductRequest struct {
	Name          *string  `json:"name" binding:"omitempty,min=1,max=200"`
	Description   *string  `json:"description" binding:"omitempty,max=1000"`
	Price         *float64 `json:"price" binding:"omitempty,gt=0"`
	CategoryID    *uint    `json:"category_id" binding:"omitempty,gt=0"`
	StockQuantity *int     `json:"stock_quantity" binding:"omitempty,gte=0"`
	IsActive      *bool    `json:"is_active"`
}

// ProductResponse represents the API response for a product
type ProductResponse struct {
	ID            uint              `json:"id"`
	Name          string            `json:"name"`
	Description   string            `json:"description"`
	Price         float64           `json:"price"`
	CategoryID    uint              `json:"category_id"`
	StockQuantity int               `json:"stock_quantity"`
	IsActive      bool              `json:"is_active"`
	CreatedAt     time.Time         `json:"created_at"`
	UpdatedAt     time.Time         `json:"updated_at"`
	Category      *CategoryResponse `json:"category,omitempty"`
}

// ProductFilter represents filter options for product queries
type ProductFilter struct {
	Name       string   `form:"name"`
	CategoryID *uint    `form:"category_id"`
	MinPrice   *float64 `form:"min_price"`
	MaxPrice   *float64 `form:"max_price"`
	MinStock   *int     `form:"min_stock"`
	MaxStock   *int     `form:"max_stock"`
	IsActive   *bool    `form:"is_active"`
	SortBy     string   `form:"sort_by"`
	SortOrder  string   `form:"sort_order"`
	Page       int      `form:"page"`
	PageSize   int      `form:"page_size"`
}

// ProductListItem is an optimized product representation for list views
type ProductListItem struct {
	ID            uint    `json:"id"`
	Name          string  `json:"name"`
	Price         float64 `json:"price"`
	CategoryID    uint    `json:"category_id"`
	CategoryName  string  `json:"category_name"`
	StockQuantity int     `json:"stock_quantity"`
	IsActive      bool    `json:"is_active"`
}

// PaginatedProductList represents a paginated list with optimized items
type PaginatedProductList struct {
	Data       []ProductListItem `json:"data"`
	Page       int               `json:"page"`
	PageSize   int               `json:"page_size"`
	TotalItems int64             `json:"total_items"`
	TotalPages int               `json:"total_pages"`
	Filters    AppliedFilters    `json:"filters"`
}

// AppliedFilters shows which filters were applied
type AppliedFilters struct {
	Name       string   `json:"name,omitempty"`
	CategoryID *uint    `json:"category_id,omitempty"`
	MinPrice   *float64 `json:"min_price,omitempty"`
	MaxPrice   *float64 `json:"max_price,omitempty"`
	MinStock   *int     `json:"min_stock,omitempty"`
	MaxStock   *int     `json:"max_stock,omitempty"`
	IsActive   *bool    `json:"is_active,omitempty"`
	SortBy     string   `json:"sort_by,omitempty"`
	SortOrder  string   `json:"sort_order,omitempty"`
}

// ToResponse converts a Product to ProductResponse
func (p *Product) ToResponse() ProductResponse {
	resp := ProductResponse{
		ID:            p.ID,
		Name:          p.Name,
		Description:   p.Description,
		Price:         p.Price,
		CategoryID:    p.CategoryID,
		StockQuantity: p.StockQuantity,
		IsActive:      p.IsActive,
		CreatedAt:     p.CreatedAt,
		UpdatedAt:     p.UpdatedAt,
	}

	if p.Category != nil {
		catResp := p.Category.ToResponse()
		resp.Category = &catResp
	}

	return resp
}

// PaginatedProductsResponse represents a paginated list of products
type PaginatedProductsResponse struct {
	Data       []ProductResponse `json:"data"`
	Page       int               `json:"page"`
	PageSize   int               `json:"page_size"`
	TotalItems int64             `json:"total_items"`
	TotalPages int               `json:"total_pages"`
}
