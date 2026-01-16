package integration

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/mytheresa/go-hiring-challenge/app/catalog"
	"github.com/mytheresa/go-hiring-challenge/app/categories"
	"github.com/mytheresa/go-hiring-challenge/models"
)

func TestCatalogIntegration_ListAndDetail(t *testing.T) {
	server := newIntegrationServer(t)

	t.Run("list returns paginated catalog with categories", func(t *testing.T) {
		resp, err := http.Get(server.URL + "/catalog?limit=2")
		require.NoError(t, err)
		defer resp.Body.Close()

		require.Equal(t, http.StatusOK, resp.StatusCode)

		var payload catalog.Response
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&payload))
		require.Len(t, payload.Products, 2)
		require.Equal(t, int64(3), payload.Total)
		require.Equal(t, "CLOTHING", payload.Products[0].Category.Code)
	})

	t.Run("detail includes variants and fallback pricing", func(t *testing.T) {
		resp, err := http.Get(server.URL + "/catalog/PROD001")
		require.NoError(t, err)
		defer resp.Body.Close()

		require.Equal(t, http.StatusOK, resp.StatusCode)

		var detail catalog.ProductDetailResponse
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&detail))
		require.Len(t, detail.Variants, 2)
		require.Equal(t, 10.99, detail.Price)
		require.Equal(t, 10.99, detail.Variants[0].Price)
		require.Equal(t, 12.50, detail.Variants[1].Price)
	})
}

func TestCategoriesIntegration_ListAndCreate(t *testing.T) {
	server := newIntegrationServer(t)

	t.Run("list returns seeded categories", func(t *testing.T) {
		resp, err := http.Get(server.URL + "/categories")
		require.NoError(t, err)
		defer resp.Body.Close()

		require.Equal(t, http.StatusOK, resp.StatusCode)

		var payload []struct {
			Code string `json:"code"`
			Name string `json:"name"`
		}
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&payload))
		require.Len(t, payload, 3)
	})

	t.Run("create adds a new category", func(t *testing.T) {
		body := strings.NewReader(`{"code":"new","name":"New Category"}`)
		resp, err := http.Post(server.URL+"/categories", "application/json", body)
		require.NoError(t, err)
		defer resp.Body.Close()

		require.Equal(t, http.StatusOK, resp.StatusCode)

		var payload struct {
			Code string `json:"code"`
			Name string `json:"name"`
		}
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&payload))
		require.Equal(t, "NEW", payload.Code)
		require.Equal(t, "New Category", payload.Name)
	})
}

func newIntegrationServer(t *testing.T) *httptest.Server {
	db := newTestDB(t)

	prodRepo := models.NewProductsRepository(db)
	catalogHandler := catalog.NewCatalogHandler(prodRepo)
	categoriesHandler := categories.NewHandler(models.NewCategoriesRepository(db))

	mux := http.NewServeMux()
	mux.HandleFunc("/catalog", catalogHandler.HandleGet)
	mux.HandleFunc("/catalog/", catalogHandler.HandleGetByCode)
	mux.HandleFunc("/categories", categoriesHandler.Handle)

	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return server
}

func newTestDB(t *testing.T) *gorm.DB {
	dsn := fmt.Sprintf("file:integration_%d?mode=memory&cache=shared&_fk=1", time.Now().UnixNano())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	require.NoError(t, err)

	require.NoError(t, db.AutoMigrate(&models.Category{}, &models.Product{}, &models.Variant{}))

	categories := []models.Category{
		{Code: "CLOTHING", Name: "Clothing"},
		{Code: "SHOES", Name: "Shoes"},
		{Code: "ACCESSORIES", Name: "Accessories"},
	}
	for i := range categories {
		require.NoError(t, db.Create(&categories[i]).Error)
	}

	categoryIDs := make(map[string]uint)
	for _, category := range categories {
		categoryIDs[category.Code] = category.ID
	}

	products := []models.Product{
		{Code: "PROD001", Price: decimal.RequireFromString("10.99"), CategoryID: categoryIDs["CLOTHING"]},
		{Code: "PROD002", Price: decimal.RequireFromString("12.50"), CategoryID: categoryIDs["SHOES"]},
		{Code: "PROD003", Price: decimal.RequireFromString("8.99"), CategoryID: categoryIDs["ACCESSORIES"]},
	}
	for i := range products {
		require.NoError(t, db.Create(&products[i]).Error)
	}

	productIDs := make(map[string]uint)
	for _, product := range products {
		productIDs[product.Code] = product.ID
	}

	variants := []models.Variant{
		{ProductID: productIDs["PROD001"], Name: "Default", SKU: "SKU001A", Price: nil},
		{ProductID: productIDs["PROD001"], Name: "Premium", SKU: "SKU001B", Price: decimalPtr("12.50")},
	}
	for _, variant := range variants {
		require.NoError(t, db.Create(&variant).Error)
	}

	return db
}

func decimalPtr(value string) *decimal.Decimal {
	v := decimal.RequireFromString(value)
	return &v
}
