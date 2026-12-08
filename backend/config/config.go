package config

import (
	"log"
	"os"
	"strconv"
)

type Config struct {
	Port        string
	DatabaseURL string
	MQTTBroker  string
	MQTTPort    string
	WeightTopic string // topic the weighbridge firmware publishes readings to

	// Pricing and collector defaults (until per-collector pricing exists)
	RatePerKg             float64
	DefaultMaterial       string
	DefaultCollectorPhone string
	DefaultCollectorName  string

	// Daraja (M-Pesa) B2C settings
	DarajaBaseURL            string // e.g. https://sandbox.safaricom.co.ke
	DarajaKey                string // consumer key
	DarajaSecret             string // consumer secret
	DarajaShortcode          string // organisation shortcode (PartyA)
	DarajaInitiator          string // API initiator username
	DarajaSecurityCredential string // initiator password encrypted with Safaricom cert
	CallbackBaseURL          string // public HTTPS base URL Daraja can reach
	CallbackSecret           string // secret path segment that authenticates Daraja callbacks

	// Load settling: one payout per load (see payouts.Settler)
	SettleSeconds       float64 // weight must hold steady this long before paying
	SettleToleranceKg   float64 // readings within this of each other count as steady
	SilenceResetSeconds float64 // no readings for this long means the load has left
}

func LoadConfig() *Config {
	return &Config{
		Port:        getEnv("PORT", "8080"),
		DatabaseURL: getEnv("DATABASE_URL", "postgres://user:password@localhost:5432/takasmart?sslmode=disable"),
		MQTTBroker:  getEnv("MQTT_BROKER", "tcp://localhost"),
		MQTTPort:    getEnv("MQTT_PORT", "1883"),
		WeightTopic: getEnv("MQTT_WEIGHT_TOPIC", "takasmart/weighbridge/01/weight"),

		RatePerKg:             getEnvFloat("RATE_PER_KG", 5.0),
		DefaultMaterial:       getEnv("DEFAULT_MATERIAL", "Plastic"),
		DefaultCollectorPhone: getEnv("DEFAULT_COLLECTOR_PHONE", "254700000000"),
		DefaultCollectorName:  getEnv("DEFAULT_COLLECTOR_NAME", "Default Collector"),

		DarajaBaseURL:            getEnv("DARAJA_BASE_URL", "https://sandbox.safaricom.co.ke"),
		DarajaKey:                getEnv("DARAJA_KEY", ""),
		DarajaSecret:             getEnv("DARAJA_SECRET", ""),
		DarajaShortcode:          getEnv("DARAJA_SHORTCODE", ""),
		DarajaInitiator:          getEnv("DARAJA_INITIATOR", "takasmart"),
		DarajaSecurityCredential: getEnv("DARAJA_SECURITY_CREDENTIAL", ""),
		CallbackBaseURL:          getEnv("CALLBACK_BASE_URL", ""),
		CallbackSecret:           getEnv("CALLBACK_SECRET", ""),

		SettleSeconds:       getEnvFloat("PAYOUT_SETTLE_SECONDS", 5),
		SettleToleranceKg:   getEnvFloat("PAYOUT_SETTLE_TOLERANCE_KG", 0.1),
		SilenceResetSeconds: getEnvFloat("PAYOUT_SILENCE_RESET_SECONDS", 10),
	}
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists && value != "" {
		return value
	}
	return fallback
}

func getEnvFloat(key string, fallback float64) float64 {
	value, exists := os.LookupEnv(key)
	if !exists || value == "" {
		return fallback
	}
	f, err := strconv.ParseFloat(value, 64)
	if err != nil {
		log.Printf("Warning: invalid %s=%q, using %v", key, value, fallback)
		return fallback
	}
	return f
}
