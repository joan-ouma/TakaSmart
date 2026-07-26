package handlers

import (
	"encoding/json"
	"net/http"
)

func HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "TakaSmart backend is running"})
}

func GetPayouts(w http.ResponseWriter, r *http.Request) {
	// Stub to return payouts for the dashboard
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode([]map[string]interface{}{})
}

func GetCollectors(w http.ResponseWriter, r *http.Request) {
	// Stub to return collectors list
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode([]map[string]interface{}{})
}
