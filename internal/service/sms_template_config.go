package service

import (
	"context"

	"aws-sam-gin/internal/model"
	"aws-sam-gin/internal/repository"
)

type CreateSmsTemplateConfigInput struct {
	PlatformAccount uint64
	SignID          string
	SignName        string
	PlatformID      string
	Name            string
	Type            string
	Content         string
	IsActive        bool
}

type UpdateSmsTemplateConfigInput struct {
	PlatformAccount uint64
	SignID          string
	SignName        string
	PlatformID      string
	Name            string
	Type            string
	Content         string
	IsActive        bool
}

type SmsTemplateConfigService interface {
	Create(ctx context.Context, input CreateSmsTemplateConfigInput) (*model.SmsTemplateConfig, error)
	List(ctx context.Context) ([]model.SmsTemplateConfig, error)
	GetByID(ctx context.Context, id uint64) (*model.SmsTemplateConfig, error)
	Update(ctx context.Context, id uint64, input UpdateSmsTemplateConfigInput) (*model.SmsTemplateConfig, error)
	Delete(ctx context.Context, id uint64) error
}

type smsTemplateConfigService struct {
	templates repository.SmsTemplateConfigRepository
}

func NewSmsTemplateConfig(templates repository.SmsTemplateConfigRepository) SmsTemplateConfigService {
	return &smsTemplateConfigService{templates: templates}
}

func (s *smsTemplateConfigService) Create(ctx context.Context, input CreateSmsTemplateConfigInput) (*model.SmsTemplateConfig, error) {
	template := &model.SmsTemplateConfig{
		PlatformAccount: input.PlatformAccount,
		SignID:          input.SignID,
		SignName:        input.SignName,
		PlatformID:      input.PlatformID,
		Name:            input.Name,
		Type:            input.Type,
		Content:         input.Content,
		IsActive:        input.IsActive,
	}
	if err := s.templates.Create(ctx, template); err != nil {
		return nil, err
	}
	return template, nil
}

func (s *smsTemplateConfigService) List(ctx context.Context) ([]model.SmsTemplateConfig, error) {
	return s.templates.List(ctx)
}

func (s *smsTemplateConfigService) GetByID(ctx context.Context, id uint64) (*model.SmsTemplateConfig, error) {
	return s.templates.GetByID(ctx, id)
}

func (s *smsTemplateConfigService) Update(
	ctx context.Context,
	id uint64,
	input UpdateSmsTemplateConfigInput,
) (*model.SmsTemplateConfig, error) {
	template, err := s.templates.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	template.PlatformAccount = input.PlatformAccount
	template.SignID = input.SignID
	template.SignName = input.SignName
	template.PlatformID = input.PlatformID
	template.Name = input.Name
	template.Type = input.Type
	template.Content = input.Content
	template.IsActive = input.IsActive
	if err := s.templates.Update(ctx, template); err != nil {
		return nil, err
	}
	return template, nil
}

func (s *smsTemplateConfigService) Delete(ctx context.Context, id uint64) error {
	return s.templates.Delete(ctx, id)
}
