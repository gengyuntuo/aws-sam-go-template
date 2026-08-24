package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"aws-sam-gin/internal/model"
	"aws-sam-gin/internal/service"

	"github.com/gin-gonic/gin"
)

type fakeSmsTemplateConfigService struct {
	create func(service.CreateSmsTemplateConfigInput) (*model.SmsTemplateConfig, error)
	update func(uint64, service.UpdateSmsTemplateConfigInput) (*model.SmsTemplateConfig, error)
}

func (f fakeSmsTemplateConfigService) Create(_ context.Context, input service.CreateSmsTemplateConfigInput) (*model.SmsTemplateConfig, error) {
	return f.create(input)
}

func (f fakeSmsTemplateConfigService) List(_ context.Context) ([]model.SmsTemplateConfig, error) {
	return nil, errors.New("not implemented")
}

func (f fakeSmsTemplateConfigService) GetByID(_ context.Context, _ uint64) (*model.SmsTemplateConfig, error) {
	return nil, errors.New("not implemented")
}

func (f fakeSmsTemplateConfigService) Update(_ context.Context, id uint64, input service.UpdateSmsTemplateConfigInput) (*model.SmsTemplateConfig, error) {
	if f.update != nil {
		return f.update(id, input)
	}
	return nil, errors.New("not implemented")
}

func (f fakeSmsTemplateConfigService) Delete(_ context.Context, _ uint64) error {
	return errors.New("not implemented")
}

func TestSmsTemplateConfigCreatePropagatesSignFields(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.POST("/sms/template-configs", NewSmsTemplateConfig(fakeSmsTemplateConfigService{
		create: func(input service.CreateSmsTemplateConfigInput) (*model.SmsTemplateConfig, error) {
			if input.SignID != "8c9a109fffcb4af58bbea3edbb5c63b5" {
				t.Fatalf("unexpected sign ID: %q", input.SignID)
			}
			if input.SignName != "公司签名" {
				t.Fatalf("unexpected sign name: %q", input.SignName)
			}
			return &model.SmsTemplateConfig{
				ID:       1,
				SignID:   input.SignID,
				SignName: input.SignName,
			}, nil
		},
	}).Create)

	body := `{"platformAccount":2,"signId":"8c9a109fffcb4af58bbea3edbb5c63b5","signName":"公司签名","platformId":"293fd3aa96f411f18c4d0c42a1e809fa","name":"ptTestNew-PT2-AlertMergeTask","type":"通知","content":"您有一条新的告警","isActive":true}`
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/sms/template-configs", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	engine.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, recorder.Code, recorder.Body.String())
	}
}

func TestSmsTemplateConfigCreateRejectsMissingSignFields(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{
			name: "missing sign ID",
			body: `{"platformAccount":2,"signName":"公司签名","platformId":"293fd3aa96f411f18c4d0c42a1e809fa","name":"template","type":"通知","content":"content","isActive":true}`,
		},
		{
			name: "missing sign name",
			body: `{"platformAccount":2,"signId":"8c9a109fffcb4af58bbea3edbb5c63b5","platformId":"293fd3aa96f411f18c4d0c42a1e809fa","name":"template","type":"通知","content":"content","isActive":true}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			engine := gin.New()
			engine.POST("/sms/template-configs", NewSmsTemplateConfig(fakeSmsTemplateConfigService{
				create: func(service.CreateSmsTemplateConfigInput) (*model.SmsTemplateConfig, error) {
					t.Fatal("service should not be called on invalid input")
					return nil, nil
				},
			}).Create)

			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPost, "/sms/template-configs", strings.NewReader(tt.body))
			request.Header.Set("Content-Type", "application/json")
			engine.ServeHTTP(recorder, request)

			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("expected status %d, got %d: %s", http.StatusBadRequest, recorder.Code, recorder.Body.String())
			}
		})
	}
}

func TestSmsTemplateConfigUpdatePropagatesSignFields(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.PUT("/sms/template-configs/:id", NewSmsTemplateConfig(fakeSmsTemplateConfigService{
		update: func(id uint64, input service.UpdateSmsTemplateConfigInput) (*model.SmsTemplateConfig, error) {
			if id != 1 {
				t.Fatalf("unexpected template ID: %d", id)
			}
			if input.SignID != "updated-sign-id" {
				t.Fatalf("unexpected sign ID: %q", input.SignID)
			}
			if input.SignName != "更新签名" {
				t.Fatalf("unexpected sign name: %q", input.SignName)
			}
			return &model.SmsTemplateConfig{ID: id, SignID: input.SignID, SignName: input.SignName}, nil
		},
	}).Update)

	body := `{"platformAccount":2,"signId":"updated-sign-id","signName":"更新签名","platformId":"platform-template-id","name":"template","type":"通知","content":"content","isActive":true}`
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPut, "/sms/template-configs/1", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	engine.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, recorder.Code, recorder.Body.String())
	}
}
