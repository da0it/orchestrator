// pkg/config/config.go
package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	ServerPort string

	// URLs сервисов
	TranscriptionServiceURL string
	RoutingServiceURL       string
	EntityServiceURL        string
	TicketServiceURL        string
}

func Load() *Config {
	_ = godotenv.Load()

	cfg := &Config{
		ServerPort:              getEnv("SERVER_PORT", "8000"),
		TranscriptionServiceURL: getEnv("TRANSCRIPTION_SERVICE_URL", "http://localhost:5000"),
		RoutingServiceURL:       getEnv("ROUTING_SERVICE_URL", "http://localhost:5002"),
		EntityServiceURL:        getEnv("ENTITY_SERVICE_URL", "http://localhost:5001"),
		TicketServiceURL:        getEnv("TICKET_SERVICE_URL", "http://localhost:8080"),
	}

	log.Printf("Orchestrator config loaded:")
	log.Printf("  - Transcription: %s", cfg.TranscriptionServiceURL)
	log.Printf("  - Routing: %s", cfg.RoutingServiceURL)
	log.Printf("  - Entity: %s", cfg.EntityServiceURL)
	log.Printf("  - Ticket: %s", cfg.TicketServiceURL)

	return cfg
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}