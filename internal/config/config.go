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
	Redis           Redis
	AWS             AWS
	SmsProvider     SmsProvider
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

type Redis struct {
	Addr     string
	Password string
	DB       int
}

type AWS struct {
	Region              string
	DynamoDBEndpoint    string
	SQSEndpoint         string
	SmsRequestsTable    string
	SmsDownlinkQueueURL string
}

type SmsProvider struct {
	BaseURL string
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

	redisDB, err := intEnv("REDIS_DB", 0)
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
		Redis: Redis{
			Addr:     os.Getenv("REDIS_ADDR"),
			Password: os.Getenv("REDIS_PASSWORD"),
			DB:       redisDB,
		},
		AWS: AWS{
			Region:              stringEnv("AWS_REGION", "us-east-1"),
			DynamoDBEndpoint:    os.Getenv("DYNAMODB_ENDPOINT"),
			SQSEndpoint:         os.Getenv("SQS_ENDPOINT"),
			SmsRequestsTable:    stringEnv("SMS_REQUESTS_TABLE", "sms_requests"),
			SmsDownlinkQueueURL: os.Getenv("SMS_DOWNLINK_QUEUE_URL"),
		},
		SmsProvider: SmsProvider{
			BaseURL: os.Getenv("SMS_PROVIDER_BASE_URL"),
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
