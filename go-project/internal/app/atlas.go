package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"

	clerk "github.com/clerk/clerk-sdk-go/v2"
)

// getAtlasURL returns the Atlas service URL from environment or default
func getAtlasURL() string {
	url := os.Getenv("ATLAS_SERVICE_URL")
	if url == "" {
		return "http://localhost:9875"
	}
	return url
}

// AtlasClient handles communication with the Atlas feature flag service
// This demonstrates how to integrate Atlas as a sidecar service with a Go backend

// FeatureProtectMiddleware creates a middleware that checks if features are allowed via Atlas
// This middleware:
// 1. Extracts the customer ID from Clerk JWT claims
// 2. Calls the Atlas service to check if all required features are enabled
// 3. Reports feature usage events to Atlas
// 4. Only allows the request to proceed if all features are enabled
//
// Example usage:
//
//	middleware := FeatureProtectMiddleware([]string{"standard-api-calls", "data-explorer"})
//	http.HandleFunc("/api/endpoint", corsMiddleware(authMiddleware(middleware(handler))))
func FeatureProtectMiddleware(featureIDs []string) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			// Get claims from context (set by ClerkAuthMiddleware)
			claimsValue := r.Context().Value(UserContextKey)
			if claimsValue == nil {
				log.Println("No user context found")
				forbidden(w, "No user context found")
				return
			}

			// Type assert to SessionClaims
			claims, ok := claimsValue.(*clerk.SessionClaims)
			if !ok {
				log.Println("Invalid user context")
				forbidden(w, "Invalid user context")
				return
			}

			// Extract customer/user ID from Clerk claims
			// In Atlas, the customer ID is used to look up subscriptions and entitlements
			customerID := claims.Subject

			// Check feature access with Atlas
			allowed, deniedFeatures, err := checkFeatureAccess(customerID, featureIDs)
			if err != nil {
				http.Error(w, "Failed to check feature access", http.StatusInternalServerError)
				return
			}

			if !allowed {
				log.Printf("Features not allowed for customer %s: %v", customerID, deniedFeatures)
				forbidden(w, "Features not allowed")
				return
			}

			// All features are allowed, continue with the request
			next(w, r)

			// Report usage events to Atlas for usage-based features
			// This is done asynchronously after the response to not block the request
			go reportFeaturesEvents(customerID, featureIDs, 1)
		}
	}
}

// checkFeatureAccess calls the Atlas service to verify if features are enabled for a customer
// This demonstrates the pattern of checking entitlements before allowing access
//
// Returns:
//   - allAllowed: true if all features are enabled
//   - deniedFeatures: list of feature IDs that are not enabled
//   - error: any error that occurred during the check
func checkFeatureAccess(customerID string, featureIDs []string) (bool, []string, error) {
	// Create request to Atlas features endpoint
	req, err := http.NewRequest("GET", getAtlasURL()+"/atlas-api/features", nil)
	if err != nil {
		log.Println("Failed to create request to Atlas service")
		return false, nil, err
	}

	// Send customer ID in header - Atlas uses this to look up the customer's subscription
	req.Header.Set("X-Customer-Id", customerID)
	req.Header.Set("Content-Type", "application/json")

	// Make request to Atlas service
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Println("Failed to make request to Atlas service:", err)
		return false, nil, err
	}
	defer resp.Body.Close()

	// Read response body
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Println("Failed to read response body:", err)
		return false, nil, err
	}

	log.Printf("Atlas API Response Status: %d", resp.StatusCode)
	log.Printf("Atlas API Response Body: %s", string(bodyBytes))

	// Parse Atlas response
	// Atlas returns a list of all features with their enabled/disabled state
	var result struct {
		Features []struct {
			ID      string `json:"id"`
			Allowed bool   `json:"allowed"`
		} `json:"features"`
	}

	if err := json.Unmarshal(bodyBytes, &result); err != nil {
		log.Println("Failed to decode response from Atlas service:", err)
		return false, nil, err
	}

	log.Printf("Parsed %d features from Atlas", len(result.Features))

	// Create a map for O(1) lookup
	featuresMap := make(map[string]bool)
	for _, feature := range result.Features {
		featuresMap[feature.ID] = feature.Allowed
	}

	// Check all requested features - ALL must be enabled
	deniedFeatures := []string{}
	for _, featureID := range featureIDs {
		allowed, exists := featuresMap[featureID]
		if !exists || !allowed {
			log.Printf("Feature not allowed: %s", featureID)
			deniedFeatures = append(deniedFeatures, featureID)
		} else {
			log.Printf("Feature allowed: %s", featureID)
		}
	}

	// Return false if any feature is denied
	if len(deniedFeatures) > 0 {
		return false, deniedFeatures, nil
	}

	return true, nil, nil
}

// reportFeaturesEvents reports feature usage to Atlas for metering and analytics
// This is used for usage-based billing and to track how features are being used
//
// Parameters:
//   - customerID: The customer's unique identifier
//   - featureIDs: List of features that were used
//   - quantity: Number of usage events to report (e.g., 1 API call, 5 credits used)
func reportFeaturesEvents(customerID string, featureIDs []string, quantity int) error {
	log.Printf("Reporting usage for features: %v (quantity: %d)", featureIDs, quantity)

	// Prepare request body matching Atlas API spec
	requestBody := map[string]any{
		"features": featureIDs,
		"quantity": quantity,
	}

	bodyJSON, err := json.Marshal(requestBody)
	if err != nil {
		log.Printf("Failed to marshal request body: %v", err)
		return err
	}

	// Create POST request to Atlas events endpoint
	req, err := http.NewRequest("POST", getAtlasURL()+"/atlas-api/features/events", bytes.NewBuffer(bodyJSON))
	if err != nil {
		log.Printf("Failed to create request to Atlas service: %v", err)
		return err
	}

	// Send customer ID in header
	req.Header.Set("X-Customer-Id", customerID)
	req.Header.Set("Content-Type", "application/json")

	// Make request to Atlas service
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("Failed to make request to Atlas service: %v", err)
		return err
	}
	defer resp.Body.Close()

	// Read response
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Failed to read response body: %v", err)
		return err
	}

	log.Printf("Atlas API Events Response - Status: %d, Body: %s", resp.StatusCode, string(bodyBytes))

	// Atlas returns 202 Accepted for successfully queued events
	if resp.StatusCode != http.StatusAccepted && resp.StatusCode != http.StatusOK {
		return fmt.Errorf("atlas service returned non-success status: %d", resp.StatusCode)
	}

	return nil
}

// createAtlasProxy creates a reverse proxy handler for Atlas API requests
// This allows the frontend to call Atlas APIs through the Go backend, which adds
// the X-Customer-Id header from the authenticated Clerk JWT
func createAtlasProxy() http.HandlerFunc {
	// Get Atlas service URL from environment
	atlasServiceURL := getAtlasURL()

	// Parse the target URL
	targetURL, err := url.Parse(atlasServiceURL)
	if err != nil {
		log.Fatalf("Invalid ATLAS_SERVICE_URL: %v", err)
	}

	// Create reverse proxy
	proxy := httputil.NewSingleHostReverseProxy(targetURL)

	// Customize the director to preserve the path
	originalDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		originalDirector(req)
		req.Host = targetURL.Host
		req.URL.Host = targetURL.Host
		req.URL.Scheme = targetURL.Scheme

		// Keep the original path (including /atlas-api/...)
		// The reverse proxy will forward it as-is
		log.Printf("Proxying request to Atlas: %s %s", req.Method, req.URL.String())
	}

	// Return handler function
	return func(w http.ResponseWriter, r *http.Request) {
		log.Printf("Received request: %s %s from %s", r.Method, r.URL.Path, r.RemoteAddr)

		// Extract customer ID from Clerk claims and add to header
		claimsValue := r.Context().Value(UserContextKey)
		if claimsValue != nil {
			if claims, ok := claimsValue.(*clerk.SessionClaims); ok {
				customerID := claims.Subject
				r.Header.Set("X-Customer-Id", customerID)
				log.Printf("Added X-Customer-Id header: %s", customerID)
			} else {
				log.Println("Warning: Could not extract customer ID from claims")
			}
		} else {
			log.Println("Warning: No user context found in request")
		}

		// Forward the request to Atlas service
		proxy.ServeHTTP(w, r)
	}
}
