package catalog

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/mytheresa/go-hiring-challenge/app/api"
	"github.com/mytheresa/go-hiring-challenge/models"
	"github.com/shopspring/decimal"
)

type Response struct {
	Products []ProductResponse `json:"products"`
	Total    int64             `json:"total"`
}

type ProductResponse struct {
	Code     string           `json:"code"`
	Price    float64          `json:"price"`
	Category CategoryResponse `json:"category"`
}

type CategoryResponse struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type CatalogHandler struct {
	repo *models.ProductsRepository
}

func NewCatalogHandler(r *models.ProductsRepository) *CatalogHandler {
	return &CatalogHandler{
		repo: r,
	}
}

func (h *CatalogHandler) HandleGet(w http.ResponseWriter, r *http.Request) {
	offset, err := parseOffset(r)
	if err != nil {
		api.ErrorResponse(w, http.StatusBadRequest, "offset must be a non-negative integer")
		return
	}

	limit, err := parseLimit(r)
	if err != nil {
		api.ErrorResponse(w, http.StatusBadRequest, "limit must be an integer between 1 and 100")
		return
	}

	category := strings.TrimSpace(r.URL.Query().Get("category"))
	priceFilter := strings.TrimSpace(r.URL.Query().Get("priceLessThan"))
	var priceLessThan *decimal.Decimal
	if priceFilter != "" {
		value, err := decimal.NewFromString(priceFilter)
		if err != nil {
			api.ErrorResponse(w, http.StatusBadRequest, "priceLessThan must be a valid decimal")
			return
		}
		priceLessThan = &value
	}

	filter := models.ProductsFilter{
		Offset:        offset,
		Limit:         limit,
		CategoryCode:  strings.ToUpper(category),
		PriceLessThan: priceLessThan,
	}

	if category == "" {
		filter.CategoryCode = ""
	}

	products, total, err := h.repo.ListProducts(filter)
	if err != nil {
		api.ErrorResponse(w, http.StatusInternalServerError, "failed to load catalog")
		return
	}

	responseProducts := make([]ProductResponse, 0, len(products))
	for _, product := range products {
		responseProducts = append(responseProducts, mapProduct(product))
	}

	api.OKResponse(w, Response{
		Products: responseProducts,
		Total:    total,
	})
}

func parseOffset(r *http.Request) (int, error) {
	raw := strings.TrimSpace(r.URL.Query().Get("offset"))
	if raw == "" {
		return 0, nil
	}

	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, err
	}

	if value < 0 {
		return 0, fmt.Errorf("offset must be a non-negative integer")
	}

	return value, nil
}

func parseLimit(r *http.Request) (int, error) {
	raw := strings.TrimSpace(r.URL.Query().Get("limit"))
	if raw == "" {
		return 10, nil
	}

	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, err
	}

	if value < 1 {
		return 0, fmt.Errorf("limit must be at least 1")
	}

	if value > 100 {
		return 100, nil
	}

	return value, nil
}

func mapProduct(p models.Product) ProductResponse {
	category := CategoryResponse{}
	if p.Category.ID != 0 {
		category = CategoryResponse{
			Code: p.Category.Code,
			Name: p.Category.Name,
		}
	}

	return ProductResponse{
		Code:     p.Code,
		Price:    p.Price.InexactFloat64(),
		Category: category,
	}
}
