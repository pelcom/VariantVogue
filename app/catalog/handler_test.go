package catalog

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"

	"github.com/mytheresa/go-hiring-challenge/models"
)

type stubCatalogRepo struct {
	listFunc func(filter models.ProductsFilter) ([]models.Product, int64, error)
	getFunc  func(code string) (*models.Product, error)
}

func (s *stubCatalogRepo) ListProducts(filter models.ProductsFilter) ([]models.Product, int64, error) {
	if s.listFunc == nil {
		return nil, 0, nil
	}
	return s.listFunc(filter)
}

func (s *stubCatalogRepo) GetProductByCode(code string) (*models.Product, error) {
	if s.getFunc == nil {
		return nil, gorm.ErrRecordNotFound
	}
	return s.getFunc(code)
}

func TestCatalogHandler_HandleGet(t *testing.T) {
	t.Run("returns products with metadata", func(t *testing.T) {
		repo := &stubCatalogRepo{
			listFunc: func(filter models.ProductsFilter) ([]models.Product, int64, error) {
				return []models.Product{
					{
						Code:  "PROD001",
						Price: decimal.RequireFromString("10.99"),
						Category: models.Category{
							ID:   1,
							Code: "CLOTHING",
							Name: "Clothing",
						},
					},
				}, 1, nil
			},
		}

		handler := NewCatalogHandler(repo)
		req := httptest.NewRequest(http.MethodGet, "/catalog", nil)
		rec := httptest.NewRecorder()

		handler.HandleGet(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))

		var resp Response
		err := json.NewDecoder(rec.Body).Decode(&resp)
		assert.NoError(t, err)
		assert.Len(t, resp.Products, 1)
		assert.Equal(t, int64(1), resp.Total)
		assert.Equal(t, "PROD001", resp.Products[0].Code)
		assert.Equal(t, "CLOTHING", resp.Products[0].Category.Code)
	})

	t.Run("passes filters to repository", func(t *testing.T) {
		var captured models.ProductsFilter
		repo := &stubCatalogRepo{
			listFunc: func(filter models.ProductsFilter) ([]models.Product, int64, error) {
				captured = filter
				return nil, 0, nil
			},
		}

		handler := NewCatalogHandler(repo)
		req := httptest.NewRequest(http.MethodGet, "/catalog?offset=5&limit=2&category=shoes&priceLessThan=12.50", nil)
		rec := httptest.NewRecorder()

		handler.HandleGet(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, 5, captured.Offset)
		assert.Equal(t, 2, captured.Limit)
		assert.Equal(t, "SHOES", captured.CategoryCode)
		assert.NotNil(t, captured.PriceLessThan)
		assert.True(t, captured.PriceLessThan.Equal(decimal.RequireFromString("12.50")))
	})

	t.Run("rejects invalid offset", func(t *testing.T) {
		repo := &stubCatalogRepo{}
		handler := NewCatalogHandler(repo)
		req := httptest.NewRequest(http.MethodGet, "/catalog?offset=-1", nil)
		rec := httptest.NewRecorder()

		handler.HandleGet(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("rejects invalid limit", func(t *testing.T) {
		repo := &stubCatalogRepo{}
		handler := NewCatalogHandler(repo)
		req := httptest.NewRequest(http.MethodGet, "/catalog?limit=0", nil)
		rec := httptest.NewRecorder()

		handler.HandleGet(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("rejects invalid price filter", func(t *testing.T) {
		repo := &stubCatalogRepo{}
		handler := NewCatalogHandler(repo)
		req := httptest.NewRequest(http.MethodGet, "/catalog?priceLessThan=foo", nil)
		rec := httptest.NewRecorder()

		handler.HandleGet(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})
}

func TestCatalogHandler_HandleGetByCode(t *testing.T) {
	t.Run("returns product detail with variant fallback", func(t *testing.T) {
		vPrice := decimal.RequireFromString("12.50")
		repo := &stubCatalogRepo{
			getFunc: func(code string) (*models.Product, error) {
				return &models.Product{
					Code:  code,
					Price: decimal.RequireFromString("15.00"),
					Category: models.Category{
						ID:   1,
						Code: "CLOTHING",
						Name: "Clothing",
					},
					Variants: []models.Variant{
						{Name: "Default", SKU: "SKU001", Price: nil},
						{Name: "Premium", SKU: "SKU002", Price: &vPrice},
					},
				}, nil
			},
		}

		handler := NewCatalogHandler(repo)
		req := httptest.NewRequest(http.MethodGet, "/catalog/PROD001", nil)
		rec := httptest.NewRecorder()

		handler.HandleGetByCode(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		var detail ProductDetailResponse
		err := json.NewDecoder(rec.Body).Decode(&detail)
		assert.NoError(t, err)
		assert.Equal(t, "PROD001", detail.Code)
		assert.Len(t, detail.Variants, 2)
		assert.Equal(t, 15.00, detail.Variants[0].Price)
		assert.Equal(t, 12.50, detail.Variants[1].Price)
	})

	t.Run("returns not found if product missing", func(t *testing.T) {
		repo := &stubCatalogRepo{
			getFunc: func(code string) (*models.Product, error) {
				return nil, gorm.ErrRecordNotFound
			},
		}

		handler := NewCatalogHandler(repo)
		req := httptest.NewRequest(http.MethodGet, "/catalog/UNKNOWN", nil)
		rec := httptest.NewRecorder()

		handler.HandleGetByCode(rec, req)

		assert.Equal(t, http.StatusNotFound, rec.Code)
	})

	t.Run("rejects empty code", func(t *testing.T) {
		repo := &stubCatalogRepo{}
		handler := NewCatalogHandler(repo)
		req := httptest.NewRequest(http.MethodGet, "/catalog/", nil)
		rec := httptest.NewRecorder()

		handler.HandleGetByCode(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})
}
