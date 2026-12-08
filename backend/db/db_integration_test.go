package db

import (
	"errors"
	"os"
	"testing"

	"github.com/joanouma/TakaSmart/backend/config"
)

// Runs only when TEST_DATABASE_URL points at a disposable Postgres database.
func TestSettlerStateRoundTrip(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	if err := Connect(&config.Config{DatabaseURL: url}); err != nil {
		t.Fatal(err)
	}
	defer Close()
	if err := InitSchema(); err != nil {
		t.Fatal(err)
	}
	if _, err := DB.Exec("DELETE FROM settler_state"); err != nil {
		t.Fatal(err)
	}

	if _, err := GetSettlerArmed(); !errors.Is(err, ErrNotFound) {
		t.Fatalf("fresh database: err = %v, want ErrNotFound", err)
	}
	for _, want := range []bool{false, true, false, false} {
		if err := SetSettlerArmed(want); err != nil {
			t.Fatal(err)
		}
		got, err := GetSettlerArmed()
		if err != nil || got != want {
			t.Fatalf("after Set(%v): got %v, err %v", want, got, err)
		}
	}
	// Schema init must be safe to run again on every start.
	if err := InitSchema(); err != nil {
		t.Fatalf("second InitSchema: %v", err)
	}
}
