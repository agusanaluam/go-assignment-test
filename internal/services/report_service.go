package services

import (
	"context"
	"sync"
	"time"

	"go-assignment-test/internal/models"
	"go-assignment-test/internal/repository"
	"go-assignment-test/pkg/cache"

	"github.com/redis/go-redis/v9"
)

const (
	dashboardCacheKey     = "dashboard:report"
	dashboardCacheTTL     = 5 * time.Minute
	lowStockThreshold     = 10
	topProductsLimit      = 10
	lowStockProductsLimit = 10
)

// ReportService handles report generation logic
type ReportService struct {
	productRepo *repository.ProductRepository
}

// NewReportService creates a new ReportService
func NewReportService(productRepo *repository.ProductRepository) *ReportService {
	return &ReportService{productRepo: productRepo}
}

// GetDashboardReport retrieves the dashboard report, using cache if available
func (s *ReportService) GetDashboardReport(ctx context.Context) (models.DashboardReport, error) {
	// Try to get from cache first
	var report models.DashboardReport
	if cache.IsAvailable() {
		err := cache.Get(ctx, dashboardCacheKey, &report)
		if err == nil {
			return report, nil
		}
		if err != redis.Nil {
			// Log error but continue to generate report
			// fmt.Printf("Cache error: %v\n", err)
		}
	}

	// Cache miss or Redis not available, generate report
	report, err := s.generateDashboardReportConcurrent()
	if err != nil {
		return models.DashboardReport{}, err
	}

	// Store in cache (non-blocking)
	if cache.IsAvailable() {
		now := time.Now()
		report.CachedAt = &now
		go cache.SetWithTTL(context.Background(), dashboardCacheKey, report, dashboardCacheTTL)
	}

	return report, nil
}

// generateDashboardReportConcurrent generates the dashboard report using parallel queries
func (s *ReportService) generateDashboardReportConcurrent() (models.DashboardReport, error) {
	var report models.DashboardReport
	var wg sync.WaitGroup
	var mu sync.Mutex

	// Error channel to collect errors from goroutines
	errChan := make(chan error, 4)

	// Track start time for performance measurement
	startTime := time.Now()

	// Goroutine 1: Get summary statistics
	wg.Add(1)
	go func() {
		defer wg.Done()
		summary, err := s.productRepo.GetReportSummary()
		if err != nil {
			errChan <- err
			return
		}
		mu.Lock()
		report.Summary = *summary
		mu.Unlock()
	}()

	// Goroutine 2: Get category statistics
	wg.Add(1)
	go func() {
		defer wg.Done()
		categoryStats, err := s.productRepo.GetCategoryStats()
		if err != nil {
			errChan <- err
			return
		}
		if categoryStats == nil {
			categoryStats = []models.CategoryStats{}
		}
		mu.Lock()
		report.CategoryStats = categoryStats
		mu.Unlock()
	}()

	// Goroutine 3: Get top products by value
	wg.Add(1)
	go func() {
		defer wg.Done()
		topProducts, err := s.productRepo.GetTopProducts(topProductsLimit)
		if err != nil {
			errChan <- err
			return
		}
		if topProducts == nil {
			topProducts = []models.ProductSummary{}
		}
		mu.Lock()
		report.TopProducts = topProducts
		mu.Unlock()
	}()

	// Goroutine 4: Get low stock products
	wg.Add(1)
	go func() {
		defer wg.Done()
		lowStockProducts, err := s.productRepo.GetLowStockProducts(lowStockThreshold, lowStockProductsLimit)
		if err != nil {
			errChan <- err
			return
		}
		if lowStockProducts == nil {
			lowStockProducts = []models.ProductSummary{}
		}
		mu.Lock()
		report.LowStockProducts = lowStockProducts
		mu.Unlock()
	}()

	// Wait for all goroutines to complete
	wg.Wait()
	close(errChan)

	// Check for any errors
	for err := range errChan {
		if err != nil {
			return report, err
		}
	}

	report.GeneratedAt = time.Now()
	report.QueryDuration = time.Since(startTime).Milliseconds()

	return report, nil
}

// InvalidateDashboardCache invalidates the dashboard cache
func (s *ReportService) InvalidateDashboardCache(ctx context.Context) error {
	if !cache.IsAvailable() {
		return nil
	}
	return cache.Delete(ctx, dashboardCacheKey)
}

// GetCacheStatus returns the current cache status
func (s *ReportService) GetCacheStatus(ctx context.Context) (map[string]interface{}, error) {
	status := map[string]interface{}{
		"redis_available":   cache.IsAvailable(),
		"cache_ttl_seconds": int(dashboardCacheTTL.Seconds()),
	}

	if cache.IsAvailable() {
		var report models.DashboardReport
		err := cache.Get(ctx, dashboardCacheKey, &report)
		if err == nil {
			status["dashboard_cached"] = true
			status["dashboard_cached_at"] = report.CachedAt
		} else {
			status["dashboard_cached"] = false
		}
	}

	return status, nil
}
