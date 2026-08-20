package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Server          Server
	Database        Database
	EnableSwaggerUI bool
}

type Server struct {
	Port              string
	GinMode           string
	ReadHeaderTimeout time.Duration
	ShutdownTimeout   time.Duration
}

type Database struct {
	DSN             string
	MaxIdleConns    int
	MaxOpenConns    int
	ConnMaxLifetime time.Duration
}

func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return Config{}, fmt.Errorf("load .env: %w", err)
	}

	maxIdleConns, err := intEnv("DB_MAX_IDLE_CONNS", 10)
	if err != nil {
		return Config{}, err
	}

	maxOpenConns, err := intEnv("DB_MAX_OPEN_CONNS", 100)
	if err != nil {
		return Config{}, err
	}

	return Config{
		Server: Server{
			Port:              stringEnv("PORT", "8080"),
			GinMode:           stringEnv("GIN_MODE", "debug"),
			ReadHeaderTimeout: 5 * time.Second,
			ShutdownTimeout:   10 * time.Second,
		},
		Database: Database{
			DSN:             os.Getenv("DATABASE_DSN"),
			MaxIdleConns:    maxIdleConns,
			MaxOpenConns:    maxOpenConns,
			ConnMaxLifetime: time.Hour,
		},
		EnableSwaggerUI: boolEnv("ENABLE_SWAGGER_UI", false),
	}, nil
}

func stringEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func intEnv(key string, fallback int) (int, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}

	parsed, err := strconv.Atoi(value)
	if err != nil || parsed < 0 {
		return 0, fmt.Errorf("%s must be a non-negative integer", key)
	}
	return parsed, nil
}

func boolEnv(key string, fallback bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}
