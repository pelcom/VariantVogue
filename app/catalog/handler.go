package catalog

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/mytheresa/go-hiring-challenge/app/api"
	"github.com/mytheresa/go-hiring-challenge/models"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type CatalogRepository interface {
	ListProducts(filter models.ProductsFilter) ([]models.Product, int64, error)
	GetProductByCode(code string) (*models.Product, error)
}

type CatalogHandler struct {
	repo CatalogRepository
}

func NewCatalogHandler(r CatalogRepository) *CatalogHandler {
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

func (h *CatalogHandler) HandleGetByCode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	code := strings.TrimPrefix(r.URL.Path, "/catalog/")
	code = strings.TrimSpace(code)
	if code == "" {
		api.ErrorResponse(w, http.StatusBadRequest, "product code is required")
		return
	}

	product, err := h.repo.GetProductByCode(code)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			api.ErrorResponse(w, http.StatusNotFound, "product not found")
			return
		}
		api.ErrorResponse(w, http.StatusInternalServerError, "failed to load product")
		return
	}

	api.OKResponse(w, mapProductDetail(*product))
}

type Response struct {
	Products []ProductResponse `json:"products"`
	Total    int64             `json:"total"`
}

type ProductResponse struct {
	Code     string           `json:"code"`
	Price    float64          `json:"price"`
	Category CategoryResponse `json:"category"`
}

type ProductDetailResponse struct {
	Code     string            `json:"code"`
	Price    float64           `json:"price"`
	Category CategoryResponse  `json:"category"`
	Variants []VariantResponse `json:"variants"`
}

type VariantResponse struct {
	Name  string  `json:"name"`
	SKU   string  `json:"sku"`
	Price float64 `json:"price"`
}

type CategoryResponse struct {
	Code string `json:"code"`
	Name string `json:"name"`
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
	return ProductResponse{
		Code:     p.Code,
		Price:    p.Price.InexactFloat64(),
		Category: mapCategory(p.Category),
	}
}

func mapProductDetail(p models.Product) ProductDetailResponse {
	detail := ProductDetailResponse{
		Code:     p.Code,
		Price:    p.Price.InexactFloat64(),
		Category: mapCategory(p.Category),
	}

	variants := make([]VariantResponse, 0, len(p.Variants))
	for _, v := range p.Variants {
		variantPrice := fallbackVariantPrice(v, detail.Price)
		variants = append(variants, VariantResponse{
			Name:  v.Name,
			SKU:   v.SKU,
			Price: variantPrice,
		})
	}

	detail.Variants = variants

	return detail
}

func fallbackVariantPrice(v models.Variant, productPrice float64) float64 {
	if v.Price != nil {
		return v.Price.InexactFloat64()
	}
	return productPrice
}

func mapCategory(value models.Category) CategoryResponse {
	if value.ID == 0 {
		return CategoryResponse{}
	}
	return CategoryResponse{
		Code: value.Code,
		Name: value.Name,
	}
}
