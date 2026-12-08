package payouts

import (
	"errors"
	"fmt"
	"log"
	"math"

	"github.com/joanouma/TakaSmart/backend/config"
	"github.com/joanouma/TakaSmart/backend/daraja"
	"github.com/joanouma/TakaSmart/backend/db"
	"github.com/joanouma/TakaSmart/backend/models"
)

// MaxWeightKg rejects implausible readings (sensor fault or overload).
const MaxWeightKg = 10000.0

// Payout statuses. A payout stays "pending" after Daraja accepts it and only
// becomes "completed" or "failed" when Daraja's result callback arrives.
const (
	StatusPending   = "pending"
	StatusCompleted = "completed"
	StatusFailed    = "failed"
)

// Process turns one weighbridge reading into a B2C payout for the default collector.
func Process(cfg *config.Config, weight float64) error {
	if math.IsNaN(weight) || math.IsInf(weight, 0) || weight <= 0 || weight > MaxWeightKg {
		return fmt.Errorf("rejected weight reading %v kg", weight)
	}

	// Daraja B2C takes whole shillings.
	amount := int(math.Floor(weight * cfg.RatePerKg))
	if amount < 1 {
		return fmt.Errorf("%.3f kg is worth less than 1 KES; no payout created", weight)
	}

	collectorID, err := db.GetCollectorIDByPhone(cfg.DefaultCollectorPhone)
	if errors.Is(err, db.ErrNotFound) {
		return fmt.Errorf("no collector registered for %s", cfg.DefaultCollectorPhone)
	}
	if err != nil {
		return fmt.Errorf("collector lookup failed: %w", err)
	}

	// Record the payout first so it exists even if the Daraja call fails.
	payoutID, err := db.InsertPayout(models.Payout{
		CollectorID: collectorID,
		Weight:      weight,
		Material:    cfg.DefaultMaterial,
		Amount:      float64(amount),
		Status:      StatusPending,
	})
	if err != nil {
		return err
	}

	conversationID, err := daraja.InitiatePayout(cfg, daraja.B2CPayoutRequest{
		PhoneNumber: cfg.DefaultCollectorPhone,
		Amount:      amount,
	})
	if err != nil {
		if statusErr := db.SetPayoutStatus(payoutID, StatusFailed); statusErr != nil {
			log.Printf("payout %d: failed to mark as failed: %v", payoutID, statusErr)
		}
		return fmt.Errorf("payout %d not sent: %w", payoutID, err)
	}

	if err := db.SetPayoutConversation(payoutID, conversationID); err != nil {
		return fmt.Errorf("payout %d sent (conversation %s) but could not be linked: %w", payoutID, conversationID, err)
	}

	log.Printf("payout %d accepted by Daraja (conversation %s, %d KES)", payoutID, conversationID, amount)
	return nil
}
