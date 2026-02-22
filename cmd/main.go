package main

import (
	"fmt"
	"os"

	"sharppay/cmd/api"
	"sharppay/pkg/db"
	"sharppay/pkg/logger"
	"github.com/joho/godotenv"
)

func main() {
	// Initialize logger
	logger.InitLogger()

	// Load environment variables
	if err := godotenv.Load(); err != nil {
		logger.Log.Warn("No .env file found, using default values")
	}

	// Initialize database
	database := db.InitDB()
	defer database.Close()

	// Initialize schema
	db.CreateSchema(database)

	// Start API server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := api.NewAPIServer(fmt.Sprintf(":%s", port), database)
	server.Start()
}
