package config

import (
	"log"

	"go-assignment-test/pkg/database"

	"os"

	"gorm.io/gorm"
)

type Application struct {
	API      APIConfig
	Database *gorm.DB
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

	// Initialize database
	if err := database.Initialize(dbConfig); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	app.API = apiConfig
	app.Database = database.GetDB()
	return nil
}
