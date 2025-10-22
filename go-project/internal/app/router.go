package app

import (
	"fmt"
	"net/http"
)

// SetupRoutes configures all HTTP routes for the application
func SetupRoutes(config *Config) {
	// Create middlewares
	authMiddleware := ClerkAuthMiddleware(config)
	corsMiddleware := CORSMiddleware()

	// Public routes
	http.HandleFunc("/health", corsMiddleware(HealthHandler))

	// Atlas API proxy - forwards all /atlas-api/* requests to Atlas service
	http.HandleFunc("/atlas-api/", corsMiddleware(authMiddleware(createAtlasProxy())))

	// Protected routes (require Clerk authentication + feature flag)
	captionsFeatureProtect := FeatureProtectMiddleware([]string{"standard-api-calls"})
	http.HandleFunc("/api/captions", corsMiddleware(authMiddleware(captionsFeatureProtect(GenerateCaptionsHandler))))
}

// PrintRoutes displays available endpoints to the console
func PrintRoutes(config *Config) {
	atlasServiceURL := getAtlasURL()

	fmt.Printf("Server starting on port %s\n", config.Port)
	fmt.Println("Authentication: Clerk (JWT Bearer tokens)")
	fmt.Println("\nEndpoints:")
	fmt.Println("  Public:")
	fmt.Printf("    GET  http://localhost:%s/health\n", config.Port)
	fmt.Println("\n  Proxy:")
	fmt.Printf("    *    http://localhost:%s/atlas-api/* → %s/atlas-api/*\n", config.Port, atlasServiceURL)
	fmt.Println("\n  Protected (Require Clerk Authentication):")
	fmt.Printf("    POST http://localhost:%s/api/captions\n", config.Port)
	fmt.Println("\n📝 Caption Generator - Returns one random Instagram caption")
	fmt.Println("   Send empty POST request (no body required)")
	fmt.Println("   Returns: { \"captions\": [\"random caption\"] }")
	fmt.Println()
}
