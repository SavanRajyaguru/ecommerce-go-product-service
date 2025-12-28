package product

import (
	"github.com/gin-gonic/gin"
	"github.com/savanrajyaguru/ecommerce-go-product-service/internal/auth"
)

func RegisterRoutes(router *gin.RouterGroup, h *ProductHandler) {
	products := router.Group("/products")
	{
		// Public or User accessible (Read-only)
		products.GET("/:id", auth.AuthMiddleware(), auth.RoleMiddleware(auth.RoleAdmin, auth.RoleUser), h.GetProduct)
		products.GET("", auth.AuthMiddleware(), auth.RoleMiddleware(auth.RoleAdmin, auth.RoleUser), h.ListProducts)

		// Admin only
		products.POST("", auth.AuthMiddleware(), auth.RoleMiddleware(auth.RoleAdmin), h.CreateProduct)
		products.PUT("/:id", auth.AuthMiddleware(), auth.RoleMiddleware(auth.RoleAdmin), h.UpdateProduct)
		products.DELETE("/:id", auth.AuthMiddleware(), auth.RoleMiddleware(auth.RoleAdmin), h.DeleteProduct)
	}
}
