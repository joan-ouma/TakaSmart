package main

import (
	"fmt"
	"github.com/joanouma/TakaSmart/backend/config"
	"github.com/joanouma/TakaSmart/backend/db"
	"github.com/joanouma/TakaSmart/backend/handlers"
	"github.com/joanouma/TakaSmart/backend/mqtt"
	"log"
	"net/http"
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
	if err := db.InsertCollector("Default Collector", "254700000000"); err != nil {
		log.Printf("Warning: Failed to insert default collector: %v", err)
	}

	// Initialize MQTT Client
	if err := mqtt.Connect(cfg); err != nil {
		log.Printf("MQTT connection failed (continuing without MQTT): %v", err)
	}

	// Setup HTTP Server Routes with CORS middleware
	http.HandleFunc("/api/health", corsMiddleware(handlers.HealthCheck))
	http.HandleFunc("/api/payouts", corsMiddleware(handlers.GetPayouts))
	http.HandleFunc("/api/collectors", corsMiddleware(handlers.GetCollectors))

	fmt.Printf("TakaSmart Backend running on port %s\n", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, nil); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
