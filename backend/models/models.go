package models

import "time"

type WasteCollector struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Phone     string    `json:"phone"`
	CreatedAt time.Time `json:"created_at"`
}

type Payout struct {
	ID          int       `json:"id"`
	CollectorID int       `json:"collector_id"`
	Weight      float64   `json:"weight"`
	Material    string    `json:"material"`
	Amount      float64   `json:"amount"`
	Status      string    `json:"status"` // e.g., "pending", "completed", "failed"
	CreatedAt   time.Time `json:"created_at"`
}
