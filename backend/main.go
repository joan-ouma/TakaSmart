package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/joanouma/TakaSmart/backend/config"
	"github.com/joanouma/TakaSmart/backend/daraja"
	"github.com/joanouma/TakaSmart/backend/db"
	"github.com/joanouma/TakaSmart/backend/handlers"
	"github.com/joanouma/TakaSmart/backend/mqtt"
)

// corsMiddleware adds CORS headers to responses
func corsMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		// Handle preflight OPTIONS request
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	}
}

func main() {
	cfg := config.LoadConfig()

	// Initialize Database
	if err := db.Connect(cfg); err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}
	defer db.Close()

	if err := db.InitSchema(); err != nil {
		log.Fatalf("Failed to initialize database schema: %v", err)
	}
	if err := db.EnsureCollector(cfg.DefaultCollectorName, cfg.DefaultCollectorPhone); err != nil {
		log.Printf("Warning: Failed to ensure default collector: %v", err)
	}

	if !daraja.Configured(cfg) {
		log.Printf("Warning: Daraja B2C is not fully configured; payouts will fail until DARAJA_* and CALLBACK_BASE_URL are set")
	}

	// Initialize MQTT Client
	if err := mqtt.Connect(cfg); err != nil {
		log.Printf("MQTT connection failed (continuing without MQTT): %v", err)
	}

	// Setup HTTP Server Routes with CORS middleware
	http.HandleFunc("/api/health", corsMiddleware(handlers.HealthCheck))
	http.HandleFunc("/api/payouts", corsMiddleware(handlers.GetPayouts))
	http.HandleFunc("/api/collectors", corsMiddleware(handlers.GetCollectors))

	// Daraja callbacks, served only under the secret path (must be reachable at CALLBACK_BASE_URL)
	if resultPath, timeoutPath := daraja.CallbackPaths(cfg); resultPath != "" {
		http.HandleFunc(resultPath, handlers.MpesaResult)
		http.HandleFunc(timeoutPath, handlers.MpesaTimeout)
	} else {
		log.Printf("Warning: CALLBACK_SECRET missing or shorter than %d characters; Daraja callbacks are disabled", daraja.MinCallbackSecretLen)
	}

	fmt.Printf("TakaSmart Backend running on port %s\n", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, nil); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
