package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"aws-sam-gin/internal/model"
	"aws-sam-gin/internal/service"
	"github.com/gin-gonic/gin"
)

type fakeSmsPlatformAccountService struct {
	create func(service.CreateSmsPlatformAccountInput) (*model.SmsPlatformAccount, error)
}

func (f fakeSmsPlatformAccountService) Create(_ context.Context, input service.CreateSmsPlatformAccountInput) (*model.SmsPlatformAccount, error) {
	return f.create(input)
}

func (f fakeSmsPlatformAccountService) List(_ context.Context) ([]model.SmsPlatformAccount, error) {
	return nil, errors.New("not implemented")
}

func (f fakeSmsPlatformAccountService) GetByID(_ context.Context, _ uint64) (*model.SmsPlatformAccount, error) {
	return nil, errors.New("not implemented")
}

func (f fakeSmsPlatformAccountService) Update(_ context.Context, _ uint64, _ service.UpdateSmsPlatformAccountInput) (*model.SmsPlatformAccount, error) {
	return nil, errors.New("not implemented")
}

func (f fakeSmsPlatformAccountService) Delete(_ context.Context, _ uint64) error {
	return errors.New("not implemented")
}

func TestCreateSmsPlatformAccountUsesEnvelope(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.POST("/sms/platform-accounts", NewSmsPlatformAccount(fakeSmsPlatformAccountService{
		create: func(input service.CreateSmsPlatformAccountInput) (*model.SmsPlatformAccount, error) {
			return &model.SmsPlatformAccount{ID: 1, Application: input.Application, Account: input.Account, Password: input.Password}, nil
		},
	}).Create)

	recorder := httptest.NewRecorder()
	body := `{"application":"alert-platform","account":"acme","password":"s3cret","isActive":true,"ipWhitelist":"10.0.0.1"}`
	request := httptest.NewRequest(http.MethodPost, "/sms/platform-accounts", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	engine.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, recorder.Code, recorder.Body.String())
	}
	if strings.Contains(recorder.Body.String(), "password") || strings.Contains(recorder.Body.String(), "s3cret") {
		t.Fatalf("response must not expose password: %s", recorder.Body.String())
	}

	var resp struct {
		Code int             `json:"code"`
		Msg  string          `json:"msg"`
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if resp.Code != 0 || resp.Msg != "success" || len(resp.Data) == 0 {
		t.Fatalf("unexpected response: %s", recorder.Body.String())
	}
}

func TestCreateSmsPlatformAccountRejectsMissingFields(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.POST("/sms/platform-accounts", NewSmsPlatformAccount(fakeSmsPlatformAccountService{
		create: func(service.CreateSmsPlatformAccountInput) (*model.SmsPlatformAccount, error) {
			t.Fatal("service should not be called on invalid input")
			return nil, nil
		},
	}).Create)

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/sms/platform-accounts", strings.NewReader(`{"account":"acme"}`))
	request.Header.Set("Content-Type", "application/json")
	engine.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, recorder.Code)
	}
}
