package config

import (
	"fmt"
	"os"
	"strings"
)

type Config struct {
	AppEnv      string
	AppPort     string
	DbUrl       string
	CorsOrigins []string
}

func Load() *Config {
	dbUser := getenv("DB_USER", "")
	dbPassword := getenv("DB_PASSWORD", "")
	dbHost := getenv("DB_HOST", "")
	dbPort := getenv("DB_PORT", "")
	dbName := getenv("DB_NAME", "")
	dbSslMode := getenv("DB_SSL_MODE", "disable")
	dbUrl := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s", dbUser, dbPassword, dbHost, dbPort, dbName, dbSslMode)

	return &Config{
		AppEnv:      getenv("APP_ENV", "development"),
		AppPort:     getenv("APP_PORT", "8080"),
		DbUrl:       dbUrl,
		CorsOrigins: strings.Split(getenv("CORS_ORIGINS", "http://localhost:3000"), ","),
	}
}

func getenv(k, fallback string) string {
	if value := os.Getenv(k); value != "" {
		return value
	}

	return fallback
}
