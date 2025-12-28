package main

import (
	"fmt"
	"log"

	"github.com/savanrajyaguru/ecommerce-go-product-service/api"
	"github.com/savanrajyaguru/ecommerce-go-product-service/config"
	"github.com/savanrajyaguru/ecommerce-go-product-service/internal/cache"
	"github.com/savanrajyaguru/ecommerce-go-product-service/internal/database"
	"github.com/savanrajyaguru/ecommerce-go-product-service/migrations"
	"github.com/savanrajyaguru/ecommerce-go-product-service/pkg/logger"
)

func main() {
	// 1. Initialize Logger
	logger.InitLogger()
	defer logger.Log.Sync()

	// 2. Load Configuration
	config.LoadConfig()

	// 3. Initialize Database
	database.ConnectDB(database.DBConfig{
		Host:     config.AppConfig.DB.Host,
		User:     config.AppConfig.DB.User,
		Password: config.AppConfig.DB.Password,
		DBName:   config.AppConfig.DB.Name,
		Port:     config.AppConfig.DB.Port,
		SSLMode:  config.AppConfig.DB.SSLMode,
	})

	// 4. Run Migrations
	migrations.RunMigrations()

	// 5. Initialize Redis
	if config.AppConfig.Redis.Host != "" {
		cache.InitRedis(config.AppConfig.Redis.Host, config.AppConfig.Redis.Port, config.AppConfig.Redis.Password)
	}

	// 6. Setup Router
	r := api.SetupRouter()

	// 7. Start Server
	addr := fmt.Sprintf(":%s", config.AppConfig.AppPort)
	log.Printf("Starting Product Service on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
