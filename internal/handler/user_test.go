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

type fakeUserService struct {
	create func(service.CreateUserInput) (*model.User, error)
	delete func(uint64) error
}

func (f fakeUserService) Create(_ context.Context, input service.CreateUserInput) (*model.User, error) {
	return f.create(input)
}

func (f fakeUserService) List(_ context.Context) ([]model.User, error) {
	return nil, errors.New("not implemented")
}

func (f fakeUserService) GetByID(_ context.Context, _ uint64) (*model.User, error) {
	return nil, errors.New("not implemented")
}

func (f fakeUserService) Update(_ context.Context, _ uint64, _ service.UpdateUserInput) (*model.User, error) {
	return nil, errors.New("not implemented")
}

func (f fakeUserService) Delete(_ context.Context, id uint64) error {
	return f.delete(id)
}

func TestCreateUserUsesEnvelope(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.POST("/users", NewUser(fakeUserService{
		create: func(input service.CreateUserInput) (*model.User, error) {
			return &model.User{ID: 1, Name: input.Name, Email: input.Email}, nil
		},
	}).Create)

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(`{"wwid":"AB1234","name":"Alice","email":"alice@example.com","isActive":true}`))
	request.Header.Set("Content-Type", "application/json")
	engine.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, recorder.Code)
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

func TestDeleteUserUsesEnvelopeWithoutData(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.DELETE("/users/:id", NewUser(fakeUserService{
		delete: func(id uint64) error { return nil },
	}).Delete)

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodDelete, "/users/1", nil)
	engine.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, recorder.Code)
	}
	if recorder.Body.String() != `{"code":0,"msg":"success"}` {
		t.Fatalf("unexpected response body: %s", recorder.Body.String())
	}
}
