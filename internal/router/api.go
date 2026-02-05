package router

import (
	"go-assignment-test/internal/config"
	"go-assignment-test/internal/handlers"
	"go-assignment-test/internal/repository"
	"go-assignment-test/internal/services"

	"github.com/gin-gonic/gin"
)

func SetupApi(app *config.Application) *gin.Engine {

	router := gin.Default()

	// Initialize repositories
	categoryRepo := repository.NewCategoryRepository(app.Database)
	productRepo := repository.NewProductRepository(app.Database)

	// Initialize services
	categoryService := services.NewCategoryService(categoryRepo)
	productService := services.NewProductService(productRepo, categoryRepo)
	reportService := services.NewReportService(productRepo)

	// Initialize handlers
	categoryHandler := handlers.NewCategoryHandler(categoryService)
	productHandler := handlers.NewProductHandler(productService)
	reportHandler := handlers.NewReportHandler(reportService)

	// Category routes
	router.POST("/categories", categoryHandler.Create)
	router.GET("/categories", categoryHandler.GetAll)
	router.GET("/categories/:id", categoryHandler.GetByID)

	// Product routes
	router.POST("/products", productHandler.Create)
	router.GET("/products", productHandler.GetAll)
	router.GET("/products/:id", productHandler.GetByID)
	router.PUT("/products/:id", productHandler.Update)
	router.DELETE("/products/:id", productHandler.Delete)

	// Report routes (for dashboard)
	router.GET("/reports/dashboard", reportHandler.GetDashboardReport)
	router.DELETE("/reports/dashboard/cache", reportHandler.InvalidateDashboardCache)
	router.GET("/reports/cache-status", reportHandler.GetCacheStatus)

	return router
}
