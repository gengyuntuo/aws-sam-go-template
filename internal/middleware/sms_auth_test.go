package middleware

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"aws-sam-gin/internal/repository"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const (
	testSMSAPIKey    = "ak_123456789012345678901234"
	testSMSSecretKey = "sk_test-secret"
)

type fakeSmsAuthenticationRepository struct {
	credential repository.SmsAPICredential
	lookupErr  error
}

type fakeSmsNonceStore struct {
	nonceErr error
	nonces   map[string]struct{}
}

func (f *fakeSmsAuthenticationRepository) GetCredentialByAPIKey(
	_ context.Context,
	_ string,
) (repository.SmsAPICredential, error) {
	if f.lookupErr != nil {
		return repository.SmsAPICredential{}, f.lookupErr
	}
	return f.credential, nil
}

func (f *fakeSmsNonceStore) Use(
	_ context.Context,
	apiKey string,
	nonce string,
	_ time.Duration,
) (bool, error) {
	if f.nonceErr != nil {
		return false, f.nonceErr
	}
	if f.nonces == nil {
		f.nonces = make(map[string]struct{})
	}
	key := apiKey + ":" + nonce
	if _, exists := f.nonces[key]; exists {
		return false, nil
	}
	f.nonces[key] = struct{}{}
	return true, nil
}

func validSmsAuthenticationRepository() *fakeSmsAuthenticationRepository {
	return &fakeSmsAuthenticationRepository{
		credential: repository.SmsAPICredential{
			AccountID: 1,
			APIKey:    testSMSAPIKey,
			SecretKey: testSMSSecretKey,
			IsActive:  true,
		},
	}
}

func newSmsAuthenticationEngine(
	repo repository.SmsAuthenticationRepository,
	nonces SmsNonceStore,
	now time.Time,
	handler gin.HandlerFunc,
) *gin.Engine {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.POST(
		"/api/v1/sms/messages/batch",
		newSmsAuthentication(repo, nonces, func() time.Time { return now }, nil),
		handler,
	)
	return engine
}

func newSignedSmsRequest(now time.Time, nonce string, body string) *http.Request {
	timestamp := formatUnixTimestamp(now)
	signature := CalculateSmsSignature(
		testSMSSecretKey,
		http.MethodPost,
		"/api/v1/sms/messages/batch",
		timestamp,
		nonce,
		[]byte(body),
	)

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/sms/messages/batch",
		strings.NewReader(body),
	)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-Api-Key", testSMSAPIKey)
	request.Header.Set("X-Timestamp", timestamp)
	request.Header.Set("X-Nonce", nonce)
	request.Header.Set("X-Signature", signature)
	return request
}

func formatUnixTimestamp(value time.Time) string {
	return strconv.FormatInt(value.Unix(), 10)
}

func TestSmsAuthenticationAcceptsValidRequestAndRestoresBody(t *testing.T) {
	now := time.Unix(1787562000, 0)
	body := `{"templateId":"template-1"}`
	engine := newSmsAuthenticationEngine(validSmsAuthenticationRepository(), &fakeSmsNonceStore{}, now, func(c *gin.Context) {
		got, err := io.ReadAll(c.Request.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		if string(got) != body {
			t.Fatalf("unexpected body: %q", got)
		}
		c.Status(http.StatusNoContent)
	})

	recorder := httptest.NewRecorder()
	engine.ServeHTTP(recorder, newSignedSmsRequest(now, "nonce-1", body))

	if recorder.Code != http.StatusNoContent {
		t.Fatalf("expected status %d, got %d: %s", http.StatusNoContent, recorder.Code, recorder.Body.String())
	}
}

func TestSmsAuthenticationRejectsInvalidRequests(t *testing.T) {
	now := time.Unix(1787562000, 0)
	body := `{"templateId":"template-1"}`
	tests := []struct {
		name   string
		repo   *fakeSmsAuthenticationRepository
		mutate func(*http.Request)
	}{
		{
			name: "invalid API key",
			repo: validSmsAuthenticationRepository(),
			mutate: func(request *http.Request) {
				request.Header.Set("X-Api-Key", "invalid")
			},
		},
		{
			name: "stale timestamp",
			repo: validSmsAuthenticationRepository(),
			mutate: func(request *http.Request) {
				request.Header.Set("X-Timestamp", formatUnixTimestamp(now.Add(-SmsAuthenticationWindow)))
			},
		},
		{
			name: "invalid signature",
			repo: validSmsAuthenticationRepository(),
			mutate: func(request *http.Request) {
				request.Header.Set("X-Signature", strings.Repeat("0", 64))
			},
		},
		{
			name: "inactive account",
			repo: &fakeSmsAuthenticationRepository{
				credential: repository.SmsAPICredential{
					APIKey:    testSMSAPIKey,
					SecretKey: testSMSSecretKey,
					IsActive:  false,
				},
			},
		},
		{
			name: "unknown API key",
			repo: &fakeSmsAuthenticationRepository{lookupErr: gorm.ErrRecordNotFound},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			called := false
			engine := newSmsAuthenticationEngine(test.repo, &fakeSmsNonceStore{}, now, func(c *gin.Context) {
				called = true
				c.Status(http.StatusNoContent)
			})
			request := newSignedSmsRequest(now, "nonce-"+test.name, body)
			if test.mutate != nil {
				test.mutate(request)
			}

			recorder := httptest.NewRecorder()
			engine.ServeHTTP(recorder, request)

			if recorder.Code != http.StatusUnauthorized {
				t.Fatalf("expected status %d, got %d: %s", http.StatusUnauthorized, recorder.Code, recorder.Body.String())
			}
			if called {
				t.Fatal("handler must not be called")
			}
		})
	}
}

func TestSmsAuthenticationRejectsTamperedBody(t *testing.T) {
	now := time.Unix(1787562000, 0)
	request := newSignedSmsRequest(now, "nonce-tampered", `{"message":"original"}`)
	request.Body = io.NopCloser(strings.NewReader(`{"message":"tampered"}`))
	engine := newSmsAuthenticationEngine(validSmsAuthenticationRepository(), &fakeSmsNonceStore{}, now, func(c *gin.Context) {
		t.Fatal("handler must not be called")
	})

	recorder := httptest.NewRecorder()
	engine.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d: %s", http.StatusUnauthorized, recorder.Code, recorder.Body.String())
	}
}

func TestSmsAuthenticationRejectsReplayedNonce(t *testing.T) {
	now := time.Unix(1787562000, 0)
	nonces := &fakeSmsNonceStore{}
	engine := newSmsAuthenticationEngine(validSmsAuthenticationRepository(), nonces, now, func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})
	body := `{"templateId":"template-1"}`

	first := httptest.NewRecorder()
	engine.ServeHTTP(first, newSignedSmsRequest(now, "nonce-replay", body))
	if first.Code != http.StatusNoContent {
		t.Fatalf("expected first status %d, got %d", http.StatusNoContent, first.Code)
	}

	second := httptest.NewRecorder()
	engine.ServeHTTP(second, newSignedSmsRequest(now, "nonce-replay", body))
	if second.Code != http.StatusUnauthorized {
		t.Fatalf("expected replay status %d, got %d: %s", http.StatusUnauthorized, second.Code, second.Body.String())
	}
}

func TestSmsAuthenticationMapsRepositoryErrors(t *testing.T) {
	now := time.Unix(1787562000, 0)
	tests := []struct {
		name   string
		repo   *fakeSmsAuthenticationRepository
		nonces *fakeSmsNonceStore
		status int
	}{
		{
			name:   "database unavailable",
			repo:   &fakeSmsAuthenticationRepository{lookupErr: repository.ErrDatabaseUnavailable},
			nonces: &fakeSmsNonceStore{},
			status: http.StatusServiceUnavailable,
		},
		{
			name:   "lookup failure",
			repo:   &fakeSmsAuthenticationRepository{lookupErr: errors.New("lookup failed")},
			nonces: &fakeSmsNonceStore{},
			status: http.StatusInternalServerError,
		},
		{
			name: "Redis failure",
			repo: &fakeSmsAuthenticationRepository{
				credential: validSmsAuthenticationRepository().credential,
			},
			nonces: &fakeSmsNonceStore{nonceErr: errors.New("nonce failed")},
			status: http.StatusServiceUnavailable,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			engine := newSmsAuthenticationEngine(test.repo, test.nonces, now, func(c *gin.Context) {
				t.Fatal("handler must not be called")
			})
			recorder := httptest.NewRecorder()
			engine.ServeHTTP(recorder, newSignedSmsRequest(now, "nonce-"+test.name, `{}`))

			if recorder.Code != test.status {
				t.Fatalf("expected status %d, got %d: %s", test.status, recorder.Code, recorder.Body.String())
			}
		})
	}
}
