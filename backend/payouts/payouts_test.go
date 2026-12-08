package payouts

import (
	"math"
	"testing"

	"github.com/joanouma/TakaSmart/backend/config"
)

// Validation runs before any DB or Daraja call, so these need no database.
func TestProcessRejectsBadWeights(t *testing.T) {
	cfg := &config.Config{RatePerKg: 5}
	for _, w := range []float64{0, -1, math.NaN(), math.Inf(1), MaxWeightKg + 1, 0.1} {
		if err := Process(cfg, w); err == nil {
			t.Errorf("Process(%v) returned nil, want error", w)
		}
	}
}
