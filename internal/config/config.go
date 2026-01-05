package config

import (
	"os"
)

type Config struct {
	// Server
	DBPath          string
	TransmissionURL string
	Port            string
	JWTSecret       string

	// Client
	ServerURL string
	Token     string
	ClientID  string
}

func Load() *Config {
	cfg := &Config{
		DBPath:          getEnv("DB_PATH", "seedbox.db"),
		TransmissionURL: getEnv("TRANSMISSION_URL", "http://localhost:9091/transmission/rpc"),
		Port:            getEnv("PORT", "8080"),
		JWTSecret:       getEnv("JWT_SECRET", "change_me_in_production"),

		ServerURL: getEnv("SERVER_URL", "http://localhost:8080"),
		Token:     getEnv("TOKEN", ""),
		ClientID:  getEnv("CLIENT_ID", "default_client"),
	}
	return cfg
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
