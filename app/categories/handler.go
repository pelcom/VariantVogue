package categories

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/mytheresa/go-hiring-challenge/app/api"
	"github.com/mytheresa/go-hiring-challenge/models"
	"gorm.io/gorm"
)

type CategoryRepository interface {
	ListCategories() ([]models.Category, error)
	CreateCategory(category *models.Category) error
	GetByCode(code string) (*models.Category, error)
}

type Handler struct {
	repo CategoryRepository
}

func NewHandler(repo CategoryRepository) *Handler {
	return &Handler{repo: repo}
}

func (h *Handler) Handle(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.handleList(w, r)
	case http.MethodPost:
		h.handleCreate(w, r)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

type categoryRequest struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type categoryResponse struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

func (h *Handler) handleList(w http.ResponseWriter, r *http.Request) {
	categories, err := h.repo.ListCategories()
	if err != nil {
		api.ErrorResponse(w, http.StatusInternalServerError, "failed to load categories")
		return
	}

	response := make([]categoryResponse, 0, len(categories))
	for _, c := range categories {
		response = append(response, mapCategory(c))
	}

	api.OKResponse(w, response)
}

func (h *Handler) handleCreate(w http.ResponseWriter, r *http.Request) {
	var req categoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.ErrorResponse(w, http.StatusBadRequest, "invalid request payload")
		return
	}

	code := strings.ToUpper(strings.TrimSpace(req.Code))
	name := strings.TrimSpace(req.Name)
	if code == "" || name == "" {
		api.ErrorResponse(w, http.StatusBadRequest, "code and name are required")
		return
	}

	if existing, err := h.repo.GetByCode(code); err == nil && existing != nil {
		api.ErrorResponse(w, http.StatusConflict, "category already exists")
		return
	} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		api.ErrorResponse(w, http.StatusInternalServerError, "failed to verify category")
		return
	}

	category := &models.Category{
		Code: code,
		Name: name,
	}

	if err := h.repo.CreateCategory(category); err != nil {
		api.ErrorResponse(w, http.StatusInternalServerError, "failed to create category")
		return
	}

	api.OKResponse(w, mapCategory(*category))
}

func mapCategory(c models.Category) categoryResponse {
	return categoryResponse{
		Code: c.Code,
		Name: c.Name,
	}
}
