package migrations

import (
	"log"

	"github.com/savanrajyaguru/ecommerce-go-product-service/internal/database"
	"github.com/savanrajyaguru/ecommerce-go-product-service/models"
)

func RunMigrations() {
	if database.DB == nil {
		log.Println("Database connection is not initialized, skipping migrations")
		return
	}

	err := database.DB.AutoMigrate(&models.Product{})
	if err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	log.Println("Migrations completed successfully")
}
