package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/joho/godotenv"
	"runonatlas/go-example/internal/app"
)

func main() {
	// Load .env file if it exists (ignore error if file doesn't exist)
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	} else {
		log.Println("Loaded environment from .env file")
	}

	// Load configuration
	config := app.NewConfig()

	// Setup routes
	app.SetupRoutes(config)

	// Print available endpoints
	app.PrintRoutes(config)

	// Start server
	addr := fmt.Sprintf(":%s", config.Port)
	log.Fatal(http.ListenAndServe(addr, nil))
}
