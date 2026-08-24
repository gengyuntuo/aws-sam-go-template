package repository

import (
	"context"

	"aws-sam-gin/internal/model"

	"gorm.io/gorm"
)

type SmsDeliveryConfiguration struct {
	AccountID  uint64
	SignID     string
	TemplateID string
}

type SmsProviderAccount struct {
	Name     string
	Password string
}

type SmsDeliveryRepository interface {
	GetDeliveryConfiguration(
		ctx context.Context,
		apiKey string,
		templateID string,
	) (SmsDeliveryConfiguration, error)
	GetProviderAccount(ctx context.Context, accountID uint64) (SmsProviderAccount, error)
}

type smsDeliveryRepository struct {
	db *gorm.DB
}

func NewSmsDelivery(db *gorm.DB) SmsDeliveryRepository {
	return &smsDeliveryRepository{db: db}
}

func (r *smsDeliveryRepository) GetDeliveryConfiguration(
	ctx context.Context,
	apiKey string,
	templateID string,
) (SmsDeliveryConfiguration, error) {
	if r.db == nil {
		return SmsDeliveryConfiguration{}, ErrDatabaseUnavailable
	}

	var config SmsDeliveryConfiguration
	err := r.db.WithContext(ctx).
		Table("sms_template_config AS template").
		Select(
			"template.platform_account AS account_id",
			"template.sign_id",
			"template.platform_id AS template_id",
		).
		Joins("JOIN sms_platform_account AS account ON account.id = template.platform_account").
		Where(
			"account.api_key = ? AND account.is_active = ? AND template.platform_id = ? AND template.is_active = ?",
			apiKey,
			true,
			templateID,
			true,
		).
		Take(&config).Error
	if err != nil {
		return SmsDeliveryConfiguration{}, err
	}
	return config, nil
}

func (r *smsDeliveryRepository) GetProviderAccount(
	ctx context.Context,
	accountID uint64,
) (SmsProviderAccount, error) {
	if r.db == nil {
		return SmsProviderAccount{}, ErrDatabaseUnavailable
	}

	var account model.SmsPlatformAccount
	if err := r.db.WithContext(ctx).
		Select("account", "password").
		Where("id = ? AND is_active = ?", accountID, true).
		First(&account).Error; err != nil {
		return SmsProviderAccount{}, err
	}
	return SmsProviderAccount{Name: account.Account, Password: account.Password}, nil
}
