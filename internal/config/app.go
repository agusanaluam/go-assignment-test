package config

import (
	"log"

	"go-assignment-test/pkg/cache"
	"go-assignment-test/pkg/database"

	"os"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type Application struct {
	API      APIConfig
	Database *gorm.DB
	Redis    *redis.Client
}

type APIConfig struct {
	Port string
}

func (app *Application) Init() error {

	// Get API configuration from environment
	apiConfig := APIConfig{
		Port: os.Getenv("PORT"),
	}

	// Get database configuration from environment
	dbConfig := database.GetConfigFromEnv()
	redisConfig := cache.GetConfigFromEnv()

	// Initialize database
	if err := database.Initialize(dbConfig); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Initialize Redis
	if err := cache.Initialize(redisConfig); err != nil {
		log.Printf("Warning: Redis not available, caching disabled: %v", err)
	}

	app.API = apiConfig
	app.Database = database.GetDB()
	app.Redis = cache.GetRedisClient()
	return nil
}
