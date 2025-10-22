package app

import (
	"log"
	"os"
)

// Config holds application configuration
type Config struct {
	Port                string
	ClerkSecretKey      string
	ClerkPublishableKey string
}

// NewConfig creates a new configuration with default or environment values
func NewConfig() *Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "9876"
	}

	clerkSecretKey := os.Getenv("CLERK_SECRET_KEY")
	if clerkSecretKey == "" {
		log.Fatal("CLERK_SECRET_KEY environment variable is required")
	}

	clerkPublishableKey := os.Getenv("CLERK_PUBLISHABLE_KEY")
	// Publishable key is optional for backend-only validation

	return &Config{
		Port:                port,
		ClerkSecretKey:      clerkSecretKey,
		ClerkPublishableKey: clerkPublishableKey,
	}
}
