package models

import (
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type ProductsRepository struct {
	db *gorm.DB
}

func NewProductsRepository(db *gorm.DB) *ProductsRepository {
	return &ProductsRepository{
		db: db,
	}
}

type ProductsFilter struct {
	Offset        int
	Limit         int
	CategoryCode  string
	PriceLessThan *decimal.Decimal
}

func (r *ProductsRepository) ListProducts(filter ProductsFilter) ([]Product, int64, error) {
	if filter.Offset < 0 {
		filter.Offset = 0
	}

	if filter.Limit == 0 {
		filter.Limit = 10
	}

	if filter.Limit < 1 {
		filter.Limit = 1
	}

	if filter.Limit > 100 {
		filter.Limit = 100
	}

	totalQuery := applyProductFilters(r.db.Model(&Product{}), filter)
	var total int64
	if err := totalQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var products []Product
	dataQuery := applyProductFilters(r.db.Model(&Product{}), filter).
		Preload("Category").
		Preload("Variants").
		Offset(filter.Offset).
		Limit(filter.Limit)

	if err := dataQuery.Find(&products).Error; err != nil {
		return nil, 0, err
	}

	return products, total, nil
}

func applyProductFilters(query *gorm.DB, filter ProductsFilter) *gorm.DB {
	if filter.CategoryCode != "" {
		query = query.
			Joins("JOIN categories ON categories.id = products.category_id").
			Where("categories.code = ?", filter.CategoryCode)
	}

	if filter.PriceLessThan != nil {
		query = query.Where("products.price < ?", filter.PriceLessThan)
	}

	return query
}

func (r *ProductsRepository) GetProductByCode(code string) (*Product, error) {
	var product Product
	if err := r.db.
		Preload("Category").
		Preload("Variants").
		Where("code = ?", code).
		First(&product).
		Error; err != nil {
		return nil, err
	}

	return &product, nil
}
