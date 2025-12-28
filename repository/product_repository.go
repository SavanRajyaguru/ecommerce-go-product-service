package repository

import (
	"context"
	"math"

	"github.com/savanrajyaguru/ecommerce-go-product-service/internal/database"
	"github.com/savanrajyaguru/ecommerce-go-product-service/models"
	"gorm.io/gorm"
)

type ProductRepository struct {
	db *gorm.DB
}

func NewProductRepository() *ProductRepository {
	return &ProductRepository{
		db: database.DB,
	}
}

type Pagination struct {
	Page       int
	Limit      int
	TotalRows  int64
	TotalPages int
	Rows       interface{}
}

func (r *ProductRepository) Create(ctx context.Context, product *models.Product) error {
	return r.db.WithContext(ctx).Create(product).Error
}

func (r *ProductRepository) Update(ctx context.Context, product *models.Product) error {
	return r.db.WithContext(ctx).Save(product).Error
}

func (r *ProductRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&models.Product{}, id).Error
}

func (r *ProductRepository) FindByID(ctx context.Context, id uint) (*models.Product, error) {
	var product models.Product
	err := r.db.WithContext(ctx).First(&product, id).Error
	if err != nil {
		return nil, err
	}
	return &product, nil
}

func (r *ProductRepository) List(ctx context.Context, page, limit int) (*Pagination, error) {
	var products []models.Product
	var totalRows int64

	offset := (page - 1) * limit

	if err := r.db.WithContext(ctx).Model(&models.Product{}).Count(&totalRows).Error; err != nil {
		return nil, err
	}

	if err := r.db.WithContext(ctx).Offset(offset).Limit(limit).Find(&products).Error; err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(totalRows) / float64(limit)))

	return &Pagination{
		Page:       page,
		Limit:      limit,
		TotalRows:  totalRows,
		TotalPages: totalPages,
		Rows:       products,
	}, nil
}
