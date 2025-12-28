package services

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/savanrajyaguru/ecommerce-go-product-service/config"
	"github.com/savanrajyaguru/ecommerce-go-product-service/internal/cache"
	"github.com/savanrajyaguru/ecommerce-go-product-service/models"
	"github.com/savanrajyaguru/ecommerce-go-product-service/repository"
	"go.uber.org/zap"
)

type ProductService struct {
	repo *repository.ProductRepository
}

func NewProductService(repo *repository.ProductRepository) *ProductService {
	return &ProductService{repo: repo}
}

func (s *ProductService) CreateProduct(ctx context.Context, product *models.Product) error {
	if product.Price < 0 {
		return fmt.Errorf("price cannot be negative")
	}
	if product.Stock < 0 {
		return fmt.Errorf("stock cannot be negative")
	}
	// Feature Flag Check handled in handler usually, or here if critical
	return s.repo.Create(ctx, product)
}

func (s *ProductService) UpdateProduct(ctx context.Context, id uint, updates *models.Product) error {
	existing, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}

	// Update fields
	existing.Name = updates.Name
	existing.Description = updates.Description
	existing.Price = updates.Price
	existing.Stock = updates.Stock
	existing.Category = updates.Category

	if err := s.repo.Update(ctx, existing); err != nil {
		return err
	}

	// Invalidate Cache
	s.invalidateCache(ctx, id)
	return nil
}

func (s *ProductService) DeleteProduct(ctx context.Context, id uint) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}
	s.invalidateCache(ctx, id)
	return nil
}

func (s *ProductService) GetProductByID(ctx context.Context, id uint) (*models.Product, error) {
	// Try Cache First
	if config.AppConfig.Redis.Host != "" && cache.RDB != nil {
		key := fmt.Sprintf("product:%d", id)
		val, err := cache.RDB.Get(ctx, key).Result()
		if err == nil {
			var product models.Product
			if err := json.Unmarshal([]byte(val), &product); err == nil {
				return &product, nil
			}
		}
	}

	// Fallback to DB
	product, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Set Cache
	if config.AppConfig.Redis.Host != "" && cache.RDB != nil {
		key := fmt.Sprintf("product:%d", id)
		if data, err := json.Marshal(product); err == nil {
			cache.RDB.Set(ctx, key, data, 10*time.Minute)
		}
	}

	return product, nil
}

func (s *ProductService) ListProducts(ctx context.Context, page, limit int) (*repository.Pagination, error) {
	return s.repo.List(ctx, page, limit)
}

func (s *ProductService) invalidateCache(ctx context.Context, id uint) {
	if config.AppConfig.Redis.Host != "" && cache.RDB != nil {
		key := fmt.Sprintf("product:%d", id)
		if err := cache.RDB.Del(ctx, key).Err(); err != nil {
			// Log but don't fail
			if logger := zap.L(); logger != nil {
				logger.Warn("Failed to invalidate cache", zap.Error(err), zap.Uint("id", id))
			}
		}
	}
}
