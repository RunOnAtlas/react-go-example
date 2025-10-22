package app

import (
	"encoding/json"
	"math/rand"
	"net/http"
)

// HealthHandler handles health check requests
func HealthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	response := Response{
		Message: "Caption Generator API is running",
		Status:  "healthy",
	}
	json.NewEncoder(w).Encode(response)
}

// GenerateCaptionsHandler handles POST requests to generate captions
func GenerateCaptionsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Mock caption options
	captions := []string{
		"Living my best life ✨",
		"Chasing sunsets and dreams 🌅",
		"Making memories one day at a time 📸",
		"Good vibes only ☀️",
		"Adventure awaits! 🌍",
		"Creating my own sunshine ☀️",
		"Weekend state of mind 🌴",
		"Just another magic Monday ✨",
		"Catch flights, not feelings ✈️",
		"Sippin' on sunshine 🍹",
	}

	selectedCaption := captions[rand.Intn(len(captions))]

	// Return single caption in array
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string][]string{
		"captions": {selectedCaption},
	})
}
