package db

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/joanouma/TakaSmart/backend/config"
	"github.com/joanouma/TakaSmart/backend/models"
	_ "github.com/lib/pq"
)

var DB *sql.DB

// ErrNotFound is returned when a lookup matches no row.
var ErrNotFound = errors.New("not found")

func Connect(cfg *config.Config) error {
	var err error
	DB, err = sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}

	if err = DB.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	fmt.Println("Successfully connected to the database")
	return nil
}

func Close() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}

func InitSchema() error {
	schema := `
	CREATE TABLE IF NOT EXISTS waste_collectors (
		id SERIAL PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		phone VARCHAR(50) NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS payouts (
		id SERIAL PRIMARY KEY,
		collector_id INT REFERENCES waste_collectors(id),
		weight NUMERIC NOT NULL,
		material VARCHAR(100) NOT NULL,
		amount NUMERIC NOT NULL,
		status VARCHAR(50) NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	ALTER TABLE payouts ADD COLUMN IF NOT EXISTS conversation_id VARCHAR(100);
	CREATE INDEX IF NOT EXISTS idx_payouts_conversation_id ON payouts(conversation_id);

	-- One row for the single weighbridge: whether the next steady load may be paid.
	CREATE TABLE IF NOT EXISTS settler_state (
		id INT PRIMARY KEY,
		armed BOOLEAN NOT NULL,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
	`
	_, err := DB.Exec(schema)
	if err != nil {
		return fmt.Errorf("failed to initialize database schema: %w", err)
	}
	return nil
}

// EnsureCollector inserts a collector with this phone number if none exists.
func EnsureCollector(name, phone string) error {
	var exists bool
	err := DB.QueryRow("SELECT EXISTS(SELECT 1 FROM waste_collectors WHERE phone = $1)", phone).Scan(&exists)
	if err != nil {
		return err
	}
	if !exists {
		_, err = DB.Exec("INSERT INTO waste_collectors (name, phone) VALUES ($1, $2)", name, phone)
		if err != nil {
			return fmt.Errorf("failed to insert collector: %w", err)
		}
	}
	return nil
}

// GetCollectorIDByPhone returns the ID of the collector with this phone number.
func GetCollectorIDByPhone(phone string) (int, error) {
	var id int
	err := DB.QueryRow("SELECT id FROM waste_collectors WHERE phone = $1 LIMIT 1", phone).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrNotFound
	}
	return id, err
}

// InsertPayout stores a payout as pending and returns its new ID.
func InsertPayout(payout models.Payout) (int, error) {
	var id int
	err := DB.QueryRow(
		"INSERT INTO payouts (collector_id, weight, material, amount, status) VALUES ($1, $2, $3, $4, $5) RETURNING id",
		payout.CollectorID, payout.Weight, payout.Material, payout.Amount, payout.Status,
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("failed to insert payout: %w", err)
	}
	return id, nil
}

// SetPayoutConversation records the Daraja ConversationID for a payout.
func SetPayoutConversation(id int, conversationID string) error {
	_, err := DB.Exec("UPDATE payouts SET conversation_id = $2 WHERE id = $1", id, conversationID)
	return err
}

// GetSettlerArmed returns whether the weighbridge may pay its next settled load.
// It returns ErrNotFound if the state has never been saved.
func GetSettlerArmed() (bool, error) {
	var armed bool
	err := DB.QueryRow("SELECT armed FROM settler_state WHERE id = 1").Scan(&armed)
	if errors.Is(err, sql.ErrNoRows) {
		return false, ErrNotFound
	}
	return armed, err
}

// SetSettlerArmed saves whether the weighbridge may pay its next settled load.
func SetSettlerArmed(armed bool) error {
	_, err := DB.Exec(`
		INSERT INTO settler_state (id, armed, updated_at) VALUES (1, $1, CURRENT_TIMESTAMP)
		ON CONFLICT (id) DO UPDATE SET armed = EXCLUDED.armed, updated_at = EXCLUDED.updated_at`, armed)
	return err
}

// SetPayoutStatus updates a payout's status by its ID.
func SetPayoutStatus(id int, status string) error {
	_, err := DB.Exec("UPDATE payouts SET status = $2 WHERE id = $1", id, status)
	return err
}

// SetPayoutStatusByConversation updates the status of the payout matching a
// Daraja ConversationID. It returns ErrNotFound if no payout matches.
func SetPayoutStatusByConversation(conversationID, status string) error {
	res, err := DB.Exec("UPDATE payouts SET status = $2 WHERE conversation_id = $1", conversationID, status)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func GetPayouts() ([]models.Payout, error) {
	rows, err := DB.Query("SELECT id, collector_id, weight, material, amount, status, created_at FROM payouts ORDER BY created_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var payouts []models.Payout
	for rows.Next() {
		var p models.Payout
		if err := rows.Scan(&p.ID, &p.CollectorID, &p.Weight, &p.Material, &p.Amount, &p.Status, &p.CreatedAt); err != nil {
			return nil, err
		}
		payouts = append(payouts, p)
	}
	return payouts, rows.Err()
}

func GetCollectors() ([]models.WasteCollector, error) {
	rows, err := DB.Query("SELECT id, name, phone, created_at FROM waste_collectors ORDER BY created_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var collectors []models.WasteCollector
	for rows.Next() {
		var c models.WasteCollector
		if err := rows.Scan(&c.ID, &c.Name, &c.Phone, &c.CreatedAt); err != nil {
			return nil, err
		}
		collectors = append(collectors, c)
	}
	return collectors, rows.Err()
}
