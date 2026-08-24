package dto

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestSmsPlatformAccountResponseHidesPasswordAndUsesCamelCase(t *testing.T) {
	response := SmsPlatformAccountResponse{
		ID:          1,
		Application: "alert-platform",
		Account:     "acme",
		IsActive:    true,
		IPWhitelist: "10.0.0.1,10.0.0.2",
		CreatedAt:   time.Date(2026, time.August, 20, 23, 0, 0, 0, time.UTC),
		UpdatedAt:   time.Date(2026, time.August, 20, 23, 1, 0, 0, time.UTC),
	}

	payload, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("marshal response: %v", err)
	}

	body := string(payload)
	for _, field := range []string{`"isActive"`, `"ipWhitelist"`, `"createdAt"`, `"updatedAt"`} {
		if !strings.Contains(body, field) {
			t.Fatalf("expected response to contain %s, got %s", field, body)
		}
	}
	if strings.Contains(body, "password") {
		t.Fatalf("response must not expose password, got %s", body)
	}
	if strings.Contains(body, "ip_whitelist") {
		t.Fatalf("did not expect snake_case field, got %s", body)
	}
}

func TestSmsTemplateConfigResponseUsesCamelCase(t *testing.T) {
	response := SmsTemplateConfigResponse{
		ID:              1,
		PlatformAccount: 2,
		SignID:          "8c9a109fffcb4af58bbea3edbb5c63b5",
		SignName:        "公司签名",
		PlatformID:      "293fd3aa96f411f18c4d0c42a1e809fa",
		Name:            "ptTestNew-PT2-AlertMergeTask",
		Type:            "通知",
		Content:         "您有一条新的告警",
		IsActive:        true,
	}

	payload, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("marshal response: %v", err)
	}

	body := string(payload)
	for _, field := range []string{`"platformAccount"`, `"signId"`, `"signName"`, `"platformId"`, `"isActive"`} {
		if !strings.Contains(body, field) {
			t.Fatalf("expected response to contain %s, got %s", field, body)
		}
	}
	for _, field := range []string{`"platform_account"`, `"sign_id"`, `"sign_name"`, `"platform_id"`} {
		if strings.Contains(body, field) {
			t.Fatalf("did not expect snake_case field %s, got %s", field, body)
		}
	}
}
