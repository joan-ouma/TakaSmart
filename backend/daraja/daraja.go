package daraja

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/joanouma/TakaSmart/backend/config"
	"net/http"
	"time"
)

type B2CPayoutRequest struct {
	PhoneNumber string
	Amount      float64
}

func InitiatePayout(cfg *config.Config, req B2CPayoutRequest) error {
	// Stub implementation for Daraja B2C payout API
	fmt.Printf("Initiating payout to %s for amount %.2f\n", req.PhoneNumber, req.Amount)
	
	// Example payload structure
	payload := map[string]interface{}{
		"InitiatorName": "takasmart",
		"SecurityCredential": "enc_password",
		"CommandID": "BusinessPayment",
		"Amount": req.Amount,
		"PartyA": "123456",
		"PartyB": req.PhoneNumber,
		"Remarks": "TakaSmart weighbridge payment",
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	// Simulated HTTP request
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Post("https://sandbox.safaricom.co.ke/mpesa/b2c/v1/paymentrequest", "application/json", bytes.NewBuffer(body))
	if err != nil {
		fmt.Printf("Simulated API call failed: %v\n", err)
		return nil // ignoring error for stub
	}
	defer resp.Body.Close()

	fmt.Println("Payout request sent successfully")
	return nil
}
