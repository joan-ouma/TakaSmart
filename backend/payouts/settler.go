package payouts

import (
	"math"
	"sync"
	"time"
)

// Settler turns the continuous stream of weight readings into one settled
// reading per load. A load is paid once: the weight must hold steady for
// Settle, then the scale must clear (or go silent) before the next load can pay.
//
// This is needed because the weighbridge publishes about once a second while
// anything is on the scale, so a single load would otherwise produce many
// payouts.
//
// Settler is safe for concurrent use. It does not call payouts itself; Observe
// reports when a load has settled and the caller decides what to do with it.
type Settler struct {
	mu sync.Mutex

	settle       time.Duration // weight must hold steady this long before paying
	tolerance    float64       // kg; readings within this of the anchor count as steady
	emptyBelow   float64       // kg; a reading at or below this means the scale is clear
	silenceLimit time.Duration // no readings for this long also means the load has left

	armed      bool      // true when the next steady load may be paid
	anchor     float64   // first reading of the current steady window
	windowFrom time.Time // when the current steady window started
	inWindow   bool
	lastSeen   time.Time
}

// SettlerConfig holds the tuning for a Settler.
type SettlerConfig struct {
	Settle       time.Duration
	Tolerance    float64
	EmptyBelow   float64
	SilenceLimit time.Duration
}

// NewSettler returns a Settler that is armed and ready for the first load.
func NewSettler(c SettlerConfig) *Settler {
	return &Settler{
		settle:       c.Settle,
		tolerance:    c.Tolerance,
		emptyBelow:   c.EmptyBelow,
		silenceLimit: c.SilenceLimit,
		armed:        true,
	}
}

// Observe records one reading taken at time now. It returns the settled weight
// and true exactly once per load, when that load should be paid.
func (s *Settler) Observe(weight float64, now time.Time) (float64, bool) {
	if math.IsNaN(weight) || math.IsInf(weight, 0) {
		return 0, false
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// Silence means the load has left, even if no zero reading arrived.
	if !s.lastSeen.IsZero() && now.Sub(s.lastSeen) > s.silenceLimit {
		s.rearm()
	}
	s.lastSeen = now

	if weight <= s.emptyBelow {
		s.rearm()
		return 0, false
	}
	if !s.armed {
		return 0, false
	}

	// Start a new steady window if there is none, or if the weight moved
	// outside tolerance. A load that keeps drifting never settles.
	if !s.inWindow || math.Abs(weight-s.anchor) > s.tolerance {
		s.anchor = weight
		s.windowFrom = now
		s.inWindow = true
		return 0, false
	}

	if now.Sub(s.windowFrom) < s.settle {
		return 0, false
	}

	// Steady for long enough: pay once and lock until the scale clears.
	s.armed = false
	s.inWindow = false
	return weight, true
}

// Armed reports whether the next steady load may be paid.
func (s *Settler) Armed() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.armed
}

// Restore sets the armed state saved before a restart. Silence is counted from
// now, not from the last reading before the restart, so a load still on the
// scale (which resumes publishing within a second) is not paid a second time.
func (s *Settler) Restore(armed bool, now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.armed = armed
	s.inWindow = false
	s.lastSeen = now
}

// Abort undoes a settle whose payment could not be recorded. The load is armed
// again, so it settles and is retried on a later reading.
func (s *Settler) Abort() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rearm()
}

// rearm makes the next load eligible for payment. Caller must hold s.mu.
func (s *Settler) rearm() {
	s.armed = true
	s.inWindow = false
}
