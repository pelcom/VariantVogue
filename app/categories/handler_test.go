package categories

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"

	"github.com/mytheresa/go-hiring-challenge/models"
)

type stubCategoriesRepo struct {
	listFunc   func() ([]models.Category, error)
	createFunc func(category *models.Category) error
	getFunc    func(code string) (*models.Category, error)
}

func (s *stubCategoriesRepo) ListCategories() ([]models.Category, error) {
	if s.listFunc == nil {
		return nil, nil
	}
	return s.listFunc()
}

func (s *stubCategoriesRepo) CreateCategory(category *models.Category) error {
	if s.createFunc == nil {
		return nil
	}
	return s.createFunc(category)
}

func (s *stubCategoriesRepo) GetByCode(code string) (*models.Category, error) {
	if s.getFunc == nil {
		return nil, gorm.ErrRecordNotFound
	}
	return s.getFunc(code)
}

func TestHandler_HandleList(t *testing.T) {
	t.Run("returns categories", func(t *testing.T) {
		repo := &stubCategoriesRepo{
			listFunc: func() ([]models.Category, error) {
				return []models.Category{
					{Code: "CLOTHING", Name: "Clothing"},
					{Code: "SHOES", Name: "Shoes"},
				}, nil
			},
		}

		handler := NewHandler(repo)
		req := httptest.NewRequest(http.MethodGet, "/categories", nil)
		rec := httptest.NewRecorder()

		handler.Handle(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))

		var resp []categoryResponse
		assert.NoError(t, json.NewDecoder(rec.Body).Decode(&resp))
		assert.Len(t, resp, 2)
		assert.Equal(t, "CLOTHING", resp[0].Code)
	})
}

func TestHandler_HandleCreate(t *testing.T) {
	t.Run("creates category successfully", func(t *testing.T) {
		repo := &stubCategoriesRepo{
			getFunc: func(code string) (*models.Category, error) {
				return nil, gorm.ErrRecordNotFound
			},
			createFunc: func(category *models.Category) error {
				return nil
			},
		}

		handler := NewHandler(repo)
		body := bytes.NewBufferString(`{"code":"new","name":"New Category"}`)
		req := httptest.NewRequest(http.MethodPost, "/categories", body)
		rec := httptest.NewRecorder()

		handler.Handle(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		var resp categoryResponse
		assert.NoError(t, json.NewDecoder(rec.Body).Decode(&resp))
		assert.Equal(t, "NEW", resp.Code)
		assert.Equal(t, "New Category", resp.Name)
	})

	t.Run("rejects missing fields", func(t *testing.T) {
		handler := NewHandler(&stubCategoriesRepo{})
		body := bytes.NewBufferString(`{"code":"","name":""}`)
		req := httptest.NewRequest(http.MethodPost, "/categories", body)
		rec := httptest.NewRecorder()

		handler.Handle(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("rejects duplicates", func(t *testing.T) {
		repo := &stubCategoriesRepo{
			getFunc: func(code string) (*models.Category, error) {
				return &models.Category{Code: code, Name: "Existing"}, nil
			},
		}

		handler := NewHandler(repo)
		body := bytes.NewBufferString(`{"code":"existing","name":"Existing"}`)
		req := httptest.NewRequest(http.MethodPost, "/categories", body)
		rec := httptest.NewRecorder()

		handler.Handle(rec, req)

		assert.Equal(t, http.StatusConflict, rec.Code)
	})
}
