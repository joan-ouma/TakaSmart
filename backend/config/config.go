package config

import (
	"os"
)

type Config struct {
	Port        string
	DatabaseURL string
	MQTTBroker  string
	MQTTPort    string
	DarajaKey   string
	DarajaSecret string
}

func LoadConfig() *Config {
	return &Config{
		Port:        getEnv("PORT", "8080"),
		DatabaseURL: getEnv("DATABASE_URL", "postgres://user:password@localhost:5432/takasmart?sslmode=disable"),
		MQTTBroker:  getEnv("MQTT_BROKER", "tcp://localhost"),
		MQTTPort:    getEnv("MQTT_PORT", "1883"),
		DarajaKey:   getEnv("DARAJA_KEY", ""),
		DarajaSecret: getEnv("DARAJA_SECRET", ""),
	}
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
