package service

import (
	"context"
	"errors"
	"testing"

	"aws-sam-gin/internal/model"
)

type fakeSmsTemplateConfigRepository struct {
	create  func(*model.SmsTemplateConfig) error
	getByID func(uint64) (*model.SmsTemplateConfig, error)
	update  func(*model.SmsTemplateConfig) error
}

func (f fakeSmsTemplateConfigRepository) Create(_ context.Context, template *model.SmsTemplateConfig) error {
	return f.create(template)
}

func (f fakeSmsTemplateConfigRepository) List(context.Context) ([]model.SmsTemplateConfig, error) {
	return nil, errors.New("not implemented")
}

func (f fakeSmsTemplateConfigRepository) GetByID(_ context.Context, id uint64) (*model.SmsTemplateConfig, error) {
	return f.getByID(id)
}

func (f fakeSmsTemplateConfigRepository) Update(_ context.Context, template *model.SmsTemplateConfig) error {
	return f.update(template)
}

func (f fakeSmsTemplateConfigRepository) Delete(context.Context, uint64) error {
	return errors.New("not implemented")
}

func TestSmsTemplateConfigCreateMapsSignFields(t *testing.T) {
	templates := NewSmsTemplateConfig(fakeSmsTemplateConfigRepository{
		create: func(template *model.SmsTemplateConfig) error {
			if template.SignID != "sign-id" {
				t.Fatalf("unexpected sign ID: %q", template.SignID)
			}
			if template.SignName != "公司签名" {
				t.Fatalf("unexpected sign name: %q", template.SignName)
			}
			return nil
		},
	})

	_, err := templates.Create(context.Background(), CreateSmsTemplateConfigInput{
		SignID:   "sign-id",
		SignName: "公司签名",
	})
	if err != nil {
		t.Fatalf("create template: %v", err)
	}
}

func TestSmsTemplateConfigUpdateMapsSignFields(t *testing.T) {
	templates := NewSmsTemplateConfig(fakeSmsTemplateConfigRepository{
		getByID: func(uint64) (*model.SmsTemplateConfig, error) {
			return &model.SmsTemplateConfig{ID: 1}, nil
		},
		update: func(template *model.SmsTemplateConfig) error {
			if template.SignID != "updated-sign-id" {
				t.Fatalf("unexpected sign ID: %q", template.SignID)
			}
			if template.SignName != "更新签名" {
				t.Fatalf("unexpected sign name: %q", template.SignName)
			}
			return nil
		},
	})

	_, err := templates.Update(context.Background(), 1, UpdateSmsTemplateConfigInput{
		SignID:   "updated-sign-id",
		SignName: "更新签名",
	})
	if err != nil {
		t.Fatalf("update template: %v", err)
	}
}
