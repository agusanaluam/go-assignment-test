package models

import "time"

// DashboardReport represents the dashboard report response
type DashboardReport struct {
	Summary          ReportSummary    `json:"summary"`
	CategoryStats    []CategoryStats  `json:"category_stats"`
	TopProducts      []ProductSummary `json:"top_products"`
	LowStockProducts []ProductSummary `json:"low_stock_products"`
	GeneratedAt      time.Time        `json:"generated_at"`
	CachedAt         *time.Time       `json:"cached_at,omitempty"`
	QueryDuration    int64            `json:"query_duration_ms,omitempty"`
}

// ReportSummary contains aggregate statistics
type ReportSummary struct {
	TotalProducts       int64   `json:"total_products"`
	ActiveProducts      int64   `json:"active_products"`
	InactiveProducts    int64   `json:"inactive_products"`
	TotalStock          int64   `json:"total_stock"`
	TotalCategories     int64   `json:"total_categories"`
	AveragePrice        float64 `json:"average_price"`
	MinPrice            float64 `json:"min_price"`
	MaxPrice            float64 `json:"max_price"`
	TotalInventoryValue float64 `json:"total_inventory_value"`
}

// CategoryStats contains statistics per category
type CategoryStats struct {
	CategoryID   uint    `json:"category_id"`
	CategoryName string  `json:"category_name"`
	ProductCount int64   `json:"product_count"`
	TotalStock   int64   `json:"total_stock"`
	AveragePrice float64 `json:"average_price"`
	TotalValue   float64 `json:"total_value"`
}

// ProductSummary is a lightweight product representation for reports
type ProductSummary struct {
	ID            uint    `json:"id"`
	Name          string  `json:"name"`
	CategoryName  string  `json:"category_name"`
	Price         float64 `json:"price"`
	StockQuantity int     `json:"stock_quantity"`
	IsActive      bool    `json:"is_active"`
}
