package products

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/internal/categories"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockRepository struct {
	mock.Mock
}

func (m *MockRepository) GetAllProducts(limit, offset int, filter ProductFilter) ([]Product, int64, error) {
	args := m.Called(limit, offset, filter)
	return args.Get(0).([]Product), args.Get(1).(int64), args.Error(2)
}

func (m *MockRepository) GetProductByCode(code string) (*Product, error) {
	args := m.Called(code)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*Product), args.Error(1)
}

func TestHandleGet(t *testing.T) {
	mockRepo := new(MockRepository)
	handler := NewCatalogHandler(mockRepo)

	expectedProducts := []Product{
		{
			Code:  "PROD001",
			Price: decimal.NewFromFloat(10.99),
			Category: categories.Category{
				Code: "clothing",
				Name: "Clothing",
			},
		},
	}

	// Default pagination and empty filter
	mockRepo.On("GetAllProducts", 10, 0, ProductFilter{Category: "", PriceLessThan: (*float64)(nil)}).Return(expectedProducts, int64(1), nil)

	req := httptest.NewRequest("GET", "/catalog", nil)
	w := httptest.NewRecorder()

	handler.HandleGet(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp Response
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, int64(1), resp.Total)
	assert.Equal(t, "PROD001", resp.Products[0].Code)
	assert.Equal(t, "Clothing", resp.Products[0].Category.Name)
}

func TestHandleGet_WithPagination(t *testing.T) {
	mockRepo := new(MockRepository)
	handler := NewCatalogHandler(mockRepo)

	mockRepo.On("GetAllProducts", 5, 10, ProductFilter{Category: "", PriceLessThan: (*float64)(nil)}).Return([]Product{}, int64(0), nil)

	req := httptest.NewRequest("GET", "/catalog?limit=5&offset=10", nil)
	w := httptest.NewRecorder()

	handler.HandleGet(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	mockRepo.AssertExpectations(t)
}

func TestHandleGetByCode_NotFound(t *testing.T) {
	mockRepo := new(MockRepository)
	handler := NewCatalogHandler(mockRepo)

	mockRepo.On("GetProductByCode", "INVALID").Return(nil, assert.AnError)

	req := httptest.NewRequest("GET", "/catalog/INVALID", nil)
	req.SetPathValue("code", "INVALID") // For Go 1.22+ PathValue
	w := httptest.NewRecorder()

	handler.HandleGetByCode(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestHandleGetByCode_Success(t *testing.T) {
	mockRepo := new(MockRepository)
	handler := NewCatalogHandler(mockRepo)

	expectedProduct := &Product{
		Code:  "PROD001",
		Price: decimal.NewFromFloat(10.00),
		Category: categories.Category{
			Code: "clothing",
			Name: "Clothing",
		},
		Variants: []Variant{
			{
				SKU:   "SKU1",
				Name:  "Variant 1",
				Price: decimal.NullDecimal{Decimal: decimal.NewFromFloat(12.00), Valid: true},
			},
			{
				SKU:   "SKU2",
				Name:  "Variant 2",
				Price: decimal.NullDecimal{Valid: false}, // Should inherit
			},
		},
	}

	mockRepo.On("GetProductByCode", "PROD001").Return(expectedProduct, nil)

	req := httptest.NewRequest("GET", "/catalog/PROD001", nil)
	req.SetPathValue("code", "PROD001")
	w := httptest.NewRecorder()

	handler.HandleGetByCode(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp ProductDetailsDTO
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, "PROD001", resp.Code)
	assert.Equal(t, 10.00, resp.Price)
	assert.Len(t, resp.Variants, 2)
	assert.Equal(t, 12.00, resp.Variants[0].Price)
	assert.Equal(t, 10.00, resp.Variants[1].Price) // Inherited
}

