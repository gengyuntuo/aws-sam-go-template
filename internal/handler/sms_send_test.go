package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"aws-sam-gin/internal/service"

	"github.com/gin-gonic/gin"
)

type fakeSmsSendService struct {
	batch                  func(service.SmsBatchSendInput) (string, error)
	personalized           func(service.SmsPersonalizedSendInput) (string, error)
	verificationCode       func(service.SmsVerificationCodeSendInput) (string, error)
	verifyVerificationCode func(service.SmsVerificationCodeVerifyInput) (string, error)
}

func (f fakeSmsSendService) SendBatch(_ context.Context, input service.SmsBatchSendInput) (string, error) {
	if f.batch == nil {
		return "", errors.New("not implemented")
	}
	return f.batch(input)
}

func (f fakeSmsSendService) SendPersonalized(_ context.Context, input service.SmsPersonalizedSendInput) (string, error) {
	if f.personalized == nil {
		return "", errors.New("not implemented")
	}
	return f.personalized(input)
}

func (f fakeSmsSendService) SendVerificationCode(_ context.Context, input service.SmsVerificationCodeSendInput) (string, error) {
	if f.verificationCode == nil {
		return "", errors.New("not implemented")
	}
	return f.verificationCode(input)
}

func (f fakeSmsSendService) VerifyCode(_ context.Context, input service.SmsVerificationCodeVerifyInput) (string, error) {
	if f.verifyVerificationCode == nil {
		return "", errors.New("not implemented")
	}
	return f.verifyVerificationCode(input)
}

func newSmsSendEngine(svc service.SmsSendService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	handler := NewSmsSend(svc)
	engine.POST("/sms/messages/batch", handler.Batch)
	engine.POST("/sms/messages/personalized", handler.Personalized)
	engine.POST("/sms/verification-codes", handler.SendVerificationCode)
	engine.POST("/sms/verification-codes/verify", handler.VerifyCode)
	return engine
}

func newAuthenticatedSmsRequest(path string, body string) *http.Request {
	request := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-Api-Key", "application-key")
	request.Header.Set("X-Timestamp", "1787562000")
	request.Header.Set("X-Nonce", "0123456789abcdef")
	request.Header.Set("X-Signature", "signature")
	return request
}

func TestSmsSendBatch(t *testing.T) {
	engine := newSmsSendEngine(fakeSmsSendService{
		batch: func(input service.SmsBatchSendInput) (string, error) {
			if input.Metadata.APIKey != "application-key" {
				t.Fatalf("unexpected API key: %q", input.Metadata.APIKey)
			}
			if input.TemplateID != "template-1" || len(input.Phones) != 2 || input.Variables["name"] != "Alice" {
				t.Fatalf("unexpected input: %+v", input)
			}
			return "batch-1", nil
		},
	})

	recorder := httptest.NewRecorder()
	engine.ServeHTTP(recorder, newAuthenticatedSmsRequest(
		"/sms/messages/batch",
		`{"templateId":"template-1","variables":{"name":"Alice"},"phones":["13400000000","13500000000"]}`,
	))

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, recorder.Code, recorder.Body.String())
	}
	if recorder.Body.String() != `{"code":0,"msg":"success","data":"batch-1"}` {
		t.Fatalf("unexpected response: %s", recorder.Body.String())
	}
}

func TestSmsSendPersonalized(t *testing.T) {
	engine := newSmsSendEngine(fakeSmsSendService{
		personalized: func(input service.SmsPersonalizedSendInput) (string, error) {
			if len(input.Messages) != 2 || input.Messages[1].Variables["code"] != "654321" {
				t.Fatalf("unexpected input: %+v", input)
			}
			return "batch-2", nil
		},
	})

	recorder := httptest.NewRecorder()
	engine.ServeHTTP(recorder, newAuthenticatedSmsRequest(
		"/sms/messages/personalized",
		`{"templateId":"template-1","messages":[{"variables":{"code":"123456"},"phone":"13400000000"},{"variables":{"code":"654321"},"phone":"13500000000"}]}`,
	))

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, recorder.Code, recorder.Body.String())
	}
}

func TestSmsSendVerificationCode(t *testing.T) {
	engine := newSmsSendEngine(fakeSmsSendService{
		verificationCode: func(input service.SmsVerificationCodeSendInput) (string, error) {
			if input.Phone != "13400000000" || input.Variables == nil {
				t.Fatalf("unexpected input: %+v", input)
			}
			return "batch-3", nil
		},
	})

	recorder := httptest.NewRecorder()
	engine.ServeHTTP(recorder, newAuthenticatedSmsRequest(
		"/sms/verification-codes",
		`{"templateId":"template-1","variables":{},"phone":"13400000000"}`,
	))

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, recorder.Code, recorder.Body.String())
	}
}

func TestSmsVerifyCode(t *testing.T) {
	engine := newSmsSendEngine(fakeSmsSendService{
		verifyVerificationCode: func(input service.SmsVerificationCodeVerifyInput) (string, error) {
			if input.Code != "123456" || input.Phone != "13400000000" {
				t.Fatalf("unexpected input: %+v", input)
			}
			return "verified", nil
		},
	})

	recorder := httptest.NewRecorder()
	engine.ServeHTTP(recorder, newAuthenticatedSmsRequest(
		"/sms/verification-codes/verify",
		`{"templateId":"template-1","code":"123456","phone":"13400000000"}`,
	))

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, recorder.Code, recorder.Body.String())
	}
}

func TestSmsSendRejectsInvalidRequest(t *testing.T) {
	engine := newSmsSendEngine(fakeSmsSendService{})
	phones := make([]string, 101)
	for i := range phones {
		phones[i] = "13400000000"
	}
	tooManyPhonesBody, err := json.Marshal(map[string]any{
		"templateId": "template-1",
		"variables":  map[string]string{},
		"phones":     phones,
	})
	if err != nil {
		t.Fatalf("marshal request body: %v", err)
	}

	tests := []struct {
		name        string
		path        string
		body        string
		withHeaders bool
	}{
		{
			name: "missing headers",
			path: "/sms/messages/batch",
			body: `{"templateId":"template-1","variables":{},"phones":["13400000000"]}`,
		},
		{
			name:        "missing variables",
			path:        "/sms/messages/batch",
			body:        `{"templateId":"template-1","phones":["13400000000"]}`,
			withHeaders: true,
		},
		{
			name:        "more than one hundred phones",
			path:        "/sms/messages/batch",
			body:        string(tooManyPhonesBody),
			withHeaders: true,
		},
		{
			name:        "personalized message missing variables",
			path:        "/sms/messages/personalized",
			body:        `{"templateId":"template-1","messages":[{"phone":"13400000000"}]}`,
			withHeaders: true,
		},
		{
			name:        "invalid verification code",
			path:        "/sms/verification-codes/verify",
			body:        `{"templateId":"template-1","code":"12345A","phone":"13400000000"}`,
			withHeaders: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			var request *http.Request
			if test.withHeaders {
				request = newAuthenticatedSmsRequest(test.path, test.body)
			} else {
				request = httptest.NewRequest(http.MethodPost, test.path, strings.NewReader(test.body))
				request.Header.Set("Content-Type", "application/json")
			}
			engine.ServeHTTP(recorder, request)

			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("expected status %d, got %d: %s", http.StatusBadRequest, recorder.Code, recorder.Body.String())
			}
		})
	}
}

func TestSmsSendReturnsInternalErrorOnServiceFailure(t *testing.T) {
	engine := newSmsSendEngine(fakeSmsSendService{
		batch: func(service.SmsBatchSendInput) (string, error) {
			return "", errors.New("boom")
		},
	})

	recorder := httptest.NewRecorder()
	engine.ServeHTTP(recorder, newAuthenticatedSmsRequest(
		"/sms/messages/batch",
		`{"templateId":"template-1","variables":{},"phones":["13400000000"]}`,
	))

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d: %s", http.StatusInternalServerError, recorder.Code, recorder.Body.String())
	}
}
