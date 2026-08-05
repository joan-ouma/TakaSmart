package db

import (
	"database/sql"
	"fmt"
	"github.com/joanouma/TakaSmart/backend/config"
	"github.com/joanouma/TakaSmart/backend/models"
	_ "github.com/lib/pq"
)

var DB *sql.DB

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
	`
	_, err := DB.Exec(schema)
	if err != nil {
		return fmt.Errorf("failed to initialize database schema: %w", err)
	}
	return nil
}

func InsertCollector(name, phone string) error {
	var exists bool
	err := DB.QueryRow("SELECT EXISTS(SELECT 1 FROM waste_collectors WHERE phone = $1)", phone).Scan(&exists)
	if err != nil {
		return err
	}
	if !exists {
		_, err = DB.Exec("INSERT INTO waste_collectors (name, phone) VALUES ($1, $2)", name, phone)
		if err != nil {
			return fmt.Errorf("failed to insert default collector: %w", err)
		}
	}
	return nil
}

func InsertPayout(payout models.Payout) error {
	_, err := DB.Exec(
		"INSERT INTO payouts (collector_id, weight, material, amount, status) VALUES ($1, $2, $3, $4, $5)",
		payout.CollectorID, payout.Weight, payout.Material, payout.Amount, payout.Status,
	)
	if err != nil {
		return fmt.Errorf("failed to insert payout: %w", err)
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
	return payouts, nil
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
	return collectors, nil
}
