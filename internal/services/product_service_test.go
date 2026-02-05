package services

import (
	"errors"
	"testing"

	"go-assignment-test/internal/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockProductRepository is a mock implementation of ProductRepository
type MockProductRepository struct {
	mock.Mock
}

func (m *MockProductRepository) Create(product *models.Product) error {
	args := m.Called(product)
	return args.Error(0)
}

func (m *MockProductRepository) GetByID(id uint) (*models.Product, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Product), args.Error(1)
}

func (m *MockProductRepository) GetPaginated(page, pageSize int) ([]models.Product, int64, error) {
	args := m.Called(page, pageSize)
	return args.Get(0).([]models.Product), args.Get(1).(int64), args.Error(2)
}

func (m *MockProductRepository) GetFilteredPaginated(filter models.ProductFilter) ([]models.ProductListItem, int64, error) {
	args := m.Called(filter)
	return args.Get(0).([]models.ProductListItem), args.Get(1).(int64), args.Error(2)
}

func (m *MockProductRepository) Update(product *models.Product) error {
	args := m.Called(product)
	return args.Error(0)
}

func (m *MockProductRepository) Delete(id uint) error {
	args := m.Called(id)
	return args.Error(0)
}

func (m *MockProductRepository) Exists(id uint) bool {
	args := m.Called(id)
	return args.Bool(0)
}

// MockCategoryRepository is a mock implementation of CategoryRepository
type MockCategoryRepository struct {
	mock.Mock
}

func (m *MockCategoryRepository) Exists(id uint) bool {
	args := m.Called(id)
	return args.Bool(0)
}

func TestProductService_Create(t *testing.T) {
	mockProductRepo := new(MockProductRepository)
	mockCategoryRepo := new(MockCategoryRepository)
	service := NewProductService(mockProductRepo, mockCategoryRepo)

	t.Run("Success", func(t *testing.T) {
		req := &models.CreateProductRequest{
			Name:          "Test Product",
			Price:         100,
			CategoryID:    1,
			StockQuantity: 10,
		}

		mockCategoryRepo.On("Exists", uint(1)).Return(true)
		mockProductRepo.On("Create", mock.AnythingOfType("*models.Product")).Return(nil)
		// After create, it reloads the product
		mockProductRepo.On("GetByID", uint(0)).Return(&models.Product{
			ID:         1,
			Name:       "Test Product",
			Price:      100,
			CategoryID: 1,
			Category:   &models.Category{ID: 1, Name: "Category 1"},
		}, nil)

		resp, err := service.Create(req)

		assert.NoError(t, err)
		assert.NotNil(t, resp)
		assert.Equal(t, "Test Product", resp.Name)
		mockCategoryRepo.AssertExpectations(t)
		mockProductRepo.AssertExpectations(t)
	})

	t.Run("CategoryNotFound", func(t *testing.T) {
		req := &models.CreateProductRequest{
			Name:       "Test Product",
			CategoryID: 99,
		}

		mockCategoryRepo.On("Exists", uint(99)).Return(false)

		resp, err := service.Create(req)

		assert.Error(t, err)
		assert.Nil(t, resp)
		assert.Equal(t, ErrCategoryNotFound, err)
	})
}

func TestProductService_GetByID(t *testing.T) {
	mockProductRepo := new(MockProductRepository)
	mockCategoryRepo := new(MockCategoryRepository)
	service := NewProductService(mockProductRepo, mockCategoryRepo)

	t.Run("Success", func(t *testing.T) {
		product := &models.Product{
			ID:         1,
			Name:       "Product 1",
			CategoryID: 1,
			Category:   &models.Category{ID: 1, Name: "Cat 1"},
		}

		mockProductRepo.On("GetByID", uint(1)).Return(product, nil)

		resp, err := service.GetByID(1)

		assert.NoError(t, err)
		assert.Equal(t, "Product 1", resp.Name)
		assert.NotNil(t, resp.Category)
	})

	t.Run("NotFound", func(t *testing.T) {
		mockProductRepo.On("GetByID", uint(99)).Return(nil, errors.New("record not found"))

		resp, err := service.GetByID(99)

		assert.Error(t, err)
		assert.Nil(t, resp)
	})
}

func TestProductService_GetAll(t *testing.T) {
	mockProductRepo := new(MockProductRepository)
	service := NewProductService(mockProductRepo, nil)

	t.Run("WithFilters", func(t *testing.T) {
		startFilter := models.ProductFilter{Name: "Test"} 
		// Service normalizes page/size
		expectedFilter := models.ProductFilter{
			Name: "Test",
			Page: 1, 
			PageSize: 10,
		}
		
		items := []models.ProductListItem{
			{ID: 1, Name: "Test Product"},
		}

		mockProductRepo.On("GetFilteredPaginated", expectedFilter).Return(items, int64(1), nil)

		result, err := service.GetAll(startFilter)

		assert.NoError(t, err)
		paginatedList, ok := result.(*models.PaginatedProductList)
		assert.True(t, ok)
		assert.Equal(t, int64(1), paginatedList.TotalItems)
	})

	t.Run("NoFilters", func(t *testing.T) {
		filter := models.ProductFilter{Page: 1, PageSize: 10}
		products := []models.Product{
			{ID: 1, Name: "Product 1"},
		}

		mockProductRepo.On("GetPaginated", 1, 10).Return(products, int64(1), nil)

		result, err := service.GetAll(filter)

		assert.NoError(t, err)
		paginatedResp, ok := result.(*models.PaginatedProductsResponse)
		assert.True(t, ok)
		assert.Equal(t, int64(1), paginatedResp.TotalItems)
	})
}

func TestProductService_Delete(t *testing.T) {
	mockProductRepo := new(MockProductRepository)
	service := NewProductService(mockProductRepo, nil)

	t.Run("Success", func(t *testing.T) {
		mockProductRepo.On("Exists", uint(1)).Return(true)
		mockProductRepo.On("Delete", uint(1)).Return(nil)

		err := service.Delete(1)

		assert.NoError(t, err)
	})

	t.Run("NotFound", func(t *testing.T) {
		mockProductRepo.On("Exists", uint(99)).Return(false)

		err := service.Delete(99)

		assert.Equal(t, ErrProductNotFound, err)
	})
}

func TestProductService_Update(t *testing.T) {
	mockProductRepo := new(MockProductRepository)
	mockCategoryRepo := new(MockCategoryRepository)
	service := NewProductService(mockProductRepo, mockCategoryRepo)

	t.Run("Success", func(t *testing.T) {
		newName := "Updated Name"
		req := &models.UpdateProductRequest{
			Name: &newName,
		}
		
		existingProduct := &models.Product{ID: 1, Name: "Old Name"}
		
		mockProductRepo.On("GetByID", uint(1)).Return(existingProduct, nil)
		mockProductRepo.On("Update", mock.AnythingOfType("*models.Product")).Return(nil)
		// Reloads after update
		mockProductRepo.On("GetByID", uint(1)).Return(&models.Product{ID: 1, Name: "Updated Name"}, nil)

		resp, err := service.Update(1, req)

		assert.NoError(t, err)
		assert.Equal(t, "Updated Name", resp.Name)
	})
	
	t.Run("CategoryNotFound", func(t *testing.T) {
		catID := uint(99)
		req := &models.UpdateProductRequest{
			CategoryID: &catID,
		}
		
		existingProduct := &models.Product{ID: 1, CategoryID: 1}
		
		mockProductRepo.On("GetByID", uint(1)).Return(existingProduct, nil)
		mockCategoryRepo.On("Exists", uint(99)).Return(false)

		_, err := service.Update(1, req)

		assert.Equal(t, ErrCategoryNotFound, err)
	})
}
