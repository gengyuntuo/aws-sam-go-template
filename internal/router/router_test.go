package router

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestHealth(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)

	New(nil, nil, nil, false, nil).ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, recorder.Code)
	}
	if recorder.Body.String() != `{"status":"ok"}` {
		t.Fatalf("unexpected response body: %s", recorder.Body.String())
	}
}

func TestCreateUserWithoutDatabase(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	body := bytes.NewBufferString(`{"wwid":"AB1234","name":"Alice","email":"alice@example.com","isActive":true}`)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/users", body)
	request.Header.Set("Content-Type", "application/json")

	New(nil, nil, nil, false, nil).ServeHTTP(recorder, request)

	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected status %d, got %d", http.StatusServiceUnavailable, recorder.Code)
	}
	if recorder.Body.String() != `{"code":1,"msg":"database unavailable"}` {
		t.Fatalf("unexpected response body: %s", recorder.Body.String())
	}
}

func TestGetUserRejectsInvalidID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/v1/users/invalid", nil)

	New(nil, nil, nil, false, nil).ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, recorder.Code)
	}
	if recorder.Body.String() != `{"code":1,"msg":"invalid user id"}` {
		t.Fatalf("unexpected response body: %s", recorder.Body.String())
	}
}

func TestSwaggerDocument(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/swagger/doc.json", nil)

	New(nil, nil, nil, false, nil).ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, recorder.Code)
	}
}

func TestSwaggerDocumentEnabled(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/swagger/doc.json", nil)

	New(nil, nil, nil, true, nil).ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, recorder.Code)
	}
}

func TestSmsSendRequiresAuthenticationDatabase(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := New(nil, nil, nil, false, nil)
	tests := []struct {
		path string
		body string
	}{
		{
			path: "/api/v1/sms/messages/batch",
			body: `{"templateId":"template-1","variables":{},"phones":["13400000000"]}`,
		},
		{
			path: "/api/v1/sms/messages/personalized",
			body: `{"templateId":"template-1","messages":[{"variables":{},"phone":"13400000000"}]}`,
		},
		{
			path: "/api/v1/sms/verification-codes",
			body: `{"templateId":"template-1","variables":{},"phone":"13400000000"}`,
		},
		{
			path: "/api/v1/sms/verification-codes/verify",
			body: `{"templateId":"template-1","code":"123456","phone":"13400000000"}`,
		},
	}

	for _, test := range tests {
		t.Run(test.path, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPost, test.path, bytes.NewBufferString(test.body))
			request.Header.Set("Content-Type", "application/json")
			request.Header.Set("X-Api-Key", "ak_123456789012345678901234")
			request.Header.Set("X-Timestamp", strconv.FormatInt(time.Now().Unix(), 10))
			request.Header.Set("X-Nonce", "0123456789abcdef")
			request.Header.Set("X-Signature", strings.Repeat("0", 64))

			engine.ServeHTTP(recorder, request)

			if recorder.Code != http.StatusServiceUnavailable {
				t.Fatalf("expected status %d, got %d: %s", http.StatusServiceUnavailable, recorder.Code, recorder.Body.String())
			}
			if recorder.Body.String() != `{"code":1,"msg":"database unavailable"}` {
				t.Fatalf("unexpected response body: %s", recorder.Body.String())
			}
		})
	}
}
