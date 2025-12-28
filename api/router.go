package api

import (
	"github.com/gin-gonic/gin"
	"github.com/savanrajyaguru/ecommerce-go-product-service/api/v1/middleware"
	productRoutes "github.com/savanrajyaguru/ecommerce-go-product-service/api/v1/product"
	"github.com/savanrajyaguru/ecommerce-go-product-service/repository"
	"github.com/savanrajyaguru/ecommerce-go-product-service/services"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	// Global Middleware
	r.Use(middleware.CORSMiddleware())

	// Dependencies
	productRepo := repository.NewProductRepository()
	productService := services.NewProductService(productRepo)
	productHandler := productRoutes.NewProductHandler(productService)

	// API Versioning
	v1 := r.Group("/v1")
	{
		productRoutes.RegisterRoutes(v1, productHandler)
	}

	return r
}
