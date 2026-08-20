package dto

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestUserResponseUsesCamelCaseJSON(t *testing.T) {
	response := UserResponse{
		ID:        1,
		Name:      "Alice",
		Email:     "alice@example.com",
		CreatedAt: time.Date(2026, time.August, 20, 23, 0, 0, 0, time.UTC),
		UpdatedAt: time.Date(2026, time.August, 20, 23, 1, 0, 0, time.UTC),
	}

	payload, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("marshal response: %v", err)
	}

	body := string(payload)
	for _, field := range []string{`"createdAt"`, `"updatedAt"`} {
		if !strings.Contains(body, field) {
			t.Fatalf("expected response to contain %s, got %s", field, body)
		}
	}
	for _, field := range []string{`"created_at"`, `"updated_at"`} {
		if strings.Contains(body, field) {
			t.Fatalf("did not expect response to contain %s, got %s", field, body)
		}
	}
}
