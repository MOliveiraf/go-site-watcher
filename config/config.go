package config

import (
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	MonitorURL     string
	MonitorInterval time.Duration
	MonitorSelector string
	TwilioSID      string
	TwilioToken    string
	TwilioFrom     string
	TwilioTo       string
}

func LoadConfig() *Config {
	// Carrega .env
	if err := godotenv.Load(); err != nil {
		log.Println("⚠️ Nenhum arquivo .env encontrado, usando variáveis do sistema")
	}

	interval, err := time.ParseDuration(getEnv("MONITOR_INTERVAL", "10m"))
	if err != nil {
		log.Fatalf("Intervalo inválido: %v", err)
	}

	return &Config{
		MonitorURL:      getEnv("MONITOR_URL", ""),
		MonitorInterval: interval,
		MonitorSelector: getEnv("MONITOR_SELECTOR", "registration-open"),
		TwilioSID:       getEnv("TWILIO_ACCOUNT_SID", ""),
		TwilioToken:     getEnv("TWILIO_AUTH_TOKEN", ""),
		TwilioFrom:      getEnv("TWILIO_FROM", ""),
		TwilioTo:        getEnv("TWILIO_TO", ""),
	}
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
