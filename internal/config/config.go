package config

import (
	"os"
)

type Config struct {
	ORIGIN_URL   string
	PORT         string
	DATABASE_URL string
}

func NewConfig() *Config {
	originUrl := getEnvVar("ORIGIN_URL", "http://localhost:4200")
	port := getEnvVar("PORT", "8080")
	databaseUrl := getEnvVar("DATABASE_URL", "trans.db")

	return &Config{
		ORIGIN_URL:   originUrl,
		PORT:         port,
		DATABASE_URL: databaseUrl,
	}
}

func getEnvVar(key string, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}

	return value
}
