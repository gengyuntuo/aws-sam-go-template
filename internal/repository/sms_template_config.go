package repository

import (
	"context"

	"aws-sam-gin/internal/model"

	"gorm.io/gorm"
)

type SmsTemplateConfigRepository interface {
	Create(ctx context.Context, template *model.SmsTemplateConfig) error
	List(ctx context.Context) ([]model.SmsTemplateConfig, error)
	GetByID(ctx context.Context, id uint64) (*model.SmsTemplateConfig, error)
	Update(ctx context.Context, template *model.SmsTemplateConfig) error
	Delete(ctx context.Context, id uint64) error
}

type smsTemplateConfigRepository struct {
	db *gorm.DB
}

func NewSmsTemplateConfig(db *gorm.DB) SmsTemplateConfigRepository {
	return &smsTemplateConfigRepository{db: db}
}

func (r *smsTemplateConfigRepository) Create(ctx context.Context, template *model.SmsTemplateConfig) error {
	if r.db == nil {
		return ErrDatabaseUnavailable
	}
	return r.db.WithContext(ctx).Create(template).Error
}

func (r *smsTemplateConfigRepository) List(ctx context.Context) ([]model.SmsTemplateConfig, error) {
	if r.db == nil {
		return nil, ErrDatabaseUnavailable
	}

	templates := make([]model.SmsTemplateConfig, 0)
	if err := r.db.WithContext(ctx).Order("id ASC").Find(&templates).Error; err != nil {
		return nil, err
	}
	return templates, nil
}

func (r *smsTemplateConfigRepository) GetByID(ctx context.Context, id uint64) (*model.SmsTemplateConfig, error) {
	if r.db == nil {
		return nil, ErrDatabaseUnavailable
	}

	var template model.SmsTemplateConfig
	if err := r.db.WithContext(ctx).First(&template, id).Error; err != nil {
		return nil, err
	}
	return &template, nil
}

func (r *smsTemplateConfigRepository) Update(ctx context.Context, template *model.SmsTemplateConfig) error {
	if r.db == nil {
		return ErrDatabaseUnavailable
	}
	return r.db.WithContext(ctx).Save(template).Error
}

func (r *smsTemplateConfigRepository) Delete(ctx context.Context, id uint64) error {
	if r.db == nil {
		return ErrDatabaseUnavailable
	}

	result := r.db.WithContext(ctx).Delete(&model.SmsTemplateConfig{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
