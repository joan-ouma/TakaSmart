package payouts

import (
	"math"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)

func newTestSettler() *Settler {
	return NewSettler(SettlerConfig{
		Settle:       5 * time.Second,
		Tolerance:    0.1,
		EmptyBelow:   0.05,
		SilenceLimit: 10 * time.Second,
	})
}

// feed sends one reading per second from start for n seconds, returning every
// settled weight it produced and the time of the last reading.
func feed(s *Settler, start time.Time, weights ...float64) (settled []float64, last time.Time) {
	last = start
	for i, w := range weights {
		now := start.Add(time.Duration(i) * time.Second)
		last = now
		if v, ok := s.Observe(w, now); ok {
			settled = append(settled, v)
		}
	}
	return settled, last
}

func repeat(w float64, n int) []float64 {
	out := make([]float64, n)
	for i := range out {
		out[i] = w
	}
	return out
}

func TestSteadyLoadPaysOnce(t *testing.T) {
	s := newTestSettler()
	// 30 seconds on the scale: many readings, exactly one payment.
	settled, _ := feed(s, t0, repeat(12.4, 30)...)
	if len(settled) != 1 {
		t.Fatalf("payments = %d, want 1 (%v)", len(settled), settled)
	}
	if settled[0] != 12.4 {
		t.Errorf("settled weight = %v, want 12.4", settled[0])
	}
}

func TestPaysOnlyAfterSettleWindow(t *testing.T) {
	s := newTestSettler()
	// Readings at 0..4s span only 4s, so nothing should pay yet.
	if settled, _ := feed(s, t0, repeat(8, 5)...); len(settled) != 0 {
		t.Fatalf("paid after 4s of steady weight: %v", settled)
	}
	if _, ok := s.Observe(8, t0.Add(5*time.Second)); !ok {
		t.Fatal("expected payment once 5s steady")
	}
}

func TestNoiseWithinToleranceDoesNotReset(t *testing.T) {
	s := newTestSettler()
	settled, _ := feed(s, t0, 10.00, 10.05, 9.97, 10.08, 9.95, 10.02, 10.00)
	if len(settled) != 1 {
		t.Fatalf("payments = %d, want 1 despite jitter inside tolerance", len(settled))
	}
}

func TestDriftingLoadNeverSettles(t *testing.T) {
	s := newTestSettler()
	// Weight climbs 0.2 kg per second while the truck is still being loaded.
	var weights []float64
	for i := 0; i < 30; i++ {
		weights = append(weights, 5+0.2*float64(i))
	}
	if settled, _ := feed(s, t0, weights...); len(settled) != 0 {
		t.Fatalf("paid a load that was still changing: %v", settled)
	}
}

func TestSecondLoadPaysAfterScaleClears(t *testing.T) {
	s := newTestSettler()
	first, last := feed(s, t0, repeat(12, 10)...)
	// Scale clears: a reading at or below the empty threshold re-arms.
	clear, last := feed(s, last.Add(time.Second), 0.0)
	if len(clear) != 0 {
		t.Fatal("a clear reading must not pay")
	}
	second, _ := feed(s, last.Add(time.Second), repeat(12, 10)...)
	if len(first) != 1 || len(second) != 1 {
		t.Fatalf("payments first=%d second=%d, want 1 and 1", len(first), len(second))
	}
}

func TestIdenticalLoadWithoutClearingIsNotPaidAgain(t *testing.T) {
	s := newTestSettler()
	settled, last := feed(s, t0, repeat(12, 10)...)
	// Same weight keeps coming back without a clear: still one payment.
	more, _ := feed(s, last.Add(time.Second), repeat(12, 20)...)
	if len(settled) != 1 || len(more) != 0 {
		t.Fatalf("settled=%d then %d more, want 1 then 0", len(settled), len(more))
	}
}

func TestSilenceRearmsWithoutZeroReading(t *testing.T) {
	s := newTestSettler()
	first, last := feed(s, t0, repeat(12, 10)...)
	// The firmware stops publishing when the scale is empty. A gap longer
	// than the silence limit means the load has left.
	resume := last.Add(11 * time.Second)
	second, _ := feed(s, resume, repeat(12, 10)...)
	if len(first) != 1 || len(second) != 1 {
		t.Fatalf("payments first=%d second=%d, want 1 and 1", len(first), len(second))
	}
}

func TestShortGapDoesNotRearm(t *testing.T) {
	s := newTestSettler()
	first, last := feed(s, t0, repeat(12, 10)...)
	// A short dropout (within the silence limit) must not cause a second payment.
	resume := last.Add(4 * time.Second)
	second, _ := feed(s, resume, repeat(12, 10)...)
	if len(first)+len(second) != 1 {
		t.Fatalf("total payments = %d, want 1 after a short gap", len(first)+len(second))
	}
}

func TestNonFiniteReadingsIgnored(t *testing.T) {
	s := newTestSettler()
	for _, w := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		if _, ok := s.Observe(w, t0); ok {
			t.Errorf("Observe(%v) paid", w)
		}
	}
}

func TestRestoredLockSurvivesRestartWithLoadStillOn(t *testing.T) {
	// Before the restart: a load was paid and the scale is locked.
	before := newTestSettler()
	if settled, _ := feed(before, t0, repeat(12, 10)...); len(settled) != 1 {
		t.Fatalf("setup: payments = %d, want 1", len(settled))
	}
	// Backend restarts 3s later with the same load still on the scale.
	restart := t0.Add(12 * time.Second)
	after := newTestSettler()
	after.Restore(false, restart)
	if settled, _ := feed(after, restart.Add(time.Second), repeat(12, 30)...); len(settled) != 0 {
		t.Fatalf("paid the same load again after restart: %v", settled)
	}
}

func TestRestoredLockReleasedWhenLoadLeftDuringDowntime(t *testing.T) {
	s := newTestSettler()
	restart := t0
	s.Restore(false, restart)
	// No readings for longer than the silence limit after restart: the load
	// left while the backend was down. The next load must pay.
	next := restart.Add(20 * time.Second)
	if settled, _ := feed(s, next, repeat(7, 10)...); len(settled) != 1 {
		t.Fatalf("payments = %d, want 1 for the next load", len(settled))
	}
}

func TestRestoredArmedPaysNormally(t *testing.T) {
	s := newTestSettler()
	s.Restore(true, t0)
	if !s.Armed() {
		t.Fatal("Armed() = false after Restore(true)")
	}
	if settled, _ := feed(s, t0, repeat(9, 10)...); len(settled) != 1 {
		t.Fatalf("payments = %d, want 1", len(settled))
	}
	if s.Armed() {
		t.Fatal("Armed() = true after paying")
	}
}

func TestAbortAllowsRetryOnLaterReading(t *testing.T) {
	s := newTestSettler()
	first, last := feed(s, t0, repeat(12, 10)...)
	if len(first) != 1 {
		t.Fatalf("setup: payments = %d, want 1", len(first))
	}
	// The payment could not be recorded, so the settle is undone.
	s.Abort()
	if !s.Armed() {
		t.Fatal("Armed() = false after Abort")
	}
	retry, _ := feed(s, last.Add(time.Second), repeat(12, 10)...)
	if len(retry) != 1 {
		t.Fatalf("retry payments = %d, want 1", len(retry))
	}
}
