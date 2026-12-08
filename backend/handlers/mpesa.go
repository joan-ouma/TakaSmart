package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/joanouma/TakaSmart/backend/daraja"
	"github.com/joanouma/TakaSmart/backend/db"
	"github.com/joanouma/TakaSmart/backend/payouts"
)

// ack writes the response body Daraja expects from a callback endpoint.
func ack(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"ResultCode": 0,
		"ResultDesc": "Accepted",
	})
}

// MpesaResult receives the final B2C outcome from Daraja.
func MpesaResult(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var cb daraja.ResultCallback
	if err := json.NewDecoder(r.Body).Decode(&cb); err != nil {
		log.Printf("mpesa result: invalid body: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	res := cb.Result
	status := payouts.StatusFailed
	if res.ResultCode == 0 {
		status = payouts.StatusCompleted
	}

	err := db.SetPayoutStatusByConversation(res.ConversationID, status)
	if errors.Is(err, db.ErrNotFound) {
		log.Printf("mpesa result: no payout for conversation %s", res.ConversationID)
	} else if err != nil {
		log.Printf("mpesa result: failed to update conversation %s: %v", res.ConversationID, err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	} else {
		log.Printf("payout for conversation %s marked %s (%s)", res.ConversationID, status, res.ResultDesc)
	}

	ack(w)
}

// MpesaTimeout receives Daraja's notice that a B2C request timed out in its queue.
func MpesaTimeout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var cb daraja.ResultCallback
	if err := json.NewDecoder(r.Body).Decode(&cb); err != nil {
		log.Printf("mpesa timeout: invalid body: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if cb.Result.ConversationID != "" {
		if err := db.SetPayoutStatusByConversation(cb.Result.ConversationID, payouts.StatusFailed); err != nil {
			log.Printf("mpesa timeout: conversation %s: %v", cb.Result.ConversationID, err)
		}
	}
	log.Printf("mpesa queue timeout for conversation %s", cb.Result.ConversationID)

	ack(w)
}
