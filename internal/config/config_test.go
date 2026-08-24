package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadReadsDotEnv(t *testing.T) {
	dir := t.TempDir()
	envPath := filepath.Join(dir, ".env")
	if err := os.WriteFile(envPath, []byte("PORT=9090\nENABLE_SWAGGER_UI=true\nDATABASE_DSN=testdsn\nREDIS_ADDR=redis:6379\nREDIS_DB=2\nAWS_REGION=cn-north-1\nSMS_REQUESTS_TABLE=test-sms-requests\nSMS_DOWNLINK_QUEUE_URL=https://sqs.example/downlink\nSMS_PROVIDER_BASE_URL=https://sms.example\n"), 0o600); err != nil {
		t.Fatalf("write .env: %v", err)
	}

	keys := []string{
		"PORT",
		"ENABLE_SWAGGER_UI",
		"DATABASE_DSN",
		"DB_MAX_IDLE_CONNS",
		"DB_MAX_OPEN_CONNS",
		"REDIS_ADDR",
		"REDIS_PASSWORD",
		"REDIS_DB",
		"AWS_REGION",
		"DYNAMODB_ENDPOINT",
		"SQS_ENDPOINT",
		"SMS_REQUESTS_TABLE",
		"SMS_DOWNLINK_QUEUE_URL",
		"SMS_PROVIDER_BASE_URL",
	}
	previous := make(map[string]string, len(keys))
	present := make(map[string]bool, len(keys))
	for _, key := range keys {
		value, ok := os.LookupEnv(key)
		previous[key] = value
		present[key] = ok
	}
	t.Cleanup(func() {
		for _, key := range keys {
			if present[key] {
				_ = os.Setenv(key, previous[key])
			} else {
				_ = os.Unsetenv(key)
			}
		}
	})

	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("get wd: %v", err)
	}
	defer func() {
		_ = os.Chdir(wd)
	}()

	if err := os.Chdir(dir); err != nil {
		t.Fatalf("chdir: %v", err)
	}

	for _, key := range keys {
		if err := os.Unsetenv(key); err != nil {
			t.Fatalf("unset %s: %v", key, err)
		}
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	if cfg.Server.Port != "9090" {
		t.Fatalf("expected port 9090, got %s", cfg.Server.Port)
	}
	if !cfg.EnableSwaggerUI {
		t.Fatalf("expected swagger ui to be enabled")
	}
	if cfg.Database.DSN != "testdsn" {
		t.Fatalf("expected database dsn from .env, got %s", cfg.Database.DSN)
	}
	if cfg.Redis.Addr != "redis:6379" || cfg.Redis.DB != 2 {
		t.Fatalf("unexpected Redis configuration: %+v", cfg.Redis)
	}
	if cfg.AWS.Region != "cn-north-1" ||
		cfg.AWS.SmsRequestsTable != "test-sms-requests" ||
		cfg.AWS.SmsDownlinkQueueURL != "https://sqs.example/downlink" {
		t.Fatalf("unexpected AWS configuration: %+v", cfg.AWS)
	}
	if cfg.SmsProvider.BaseURL != "https://sms.example" {
		t.Fatalf("unexpected SMS provider configuration: %+v", cfg.SmsProvider)
	}
}
