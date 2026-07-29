package handlers

import (
	"encoding/json"
	"net/http"
	"github.com/joanouma/TakaSmart/backend/db"
	"github.com/joanouma/TakaSmart/backend/models"
)

func HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "TakaSmart backend is running"})
}

func GetPayouts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	payouts, err := db.GetPayouts()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Failed to fetch payouts"})
		return
	}
	w.WriteHeader(http.StatusOK)
	if payouts == nil {
		payouts = []models.Payout{} // prevent returning null
	}
	json.NewEncoder(w).Encode(payouts)
}

func GetCollectors(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	collectors, err := db.GetCollectors()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Failed to fetch collectors"})
		return
	}
	w.WriteHeader(http.StatusOK)
	if collectors == nil {
		collectors = []models.WasteCollector{} // prevent returning null
	}
	json.NewEncoder(w).Encode(collectors)
}
