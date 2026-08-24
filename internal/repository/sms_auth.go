package repository

import (
	"context"

	"aws-sam-gin/internal/model"

	"gorm.io/gorm"
)

type SmsAPICredential struct {
	AccountID uint64
	APIKey    string
	SecretKey string
	IsActive  bool
}

type SmsAuthenticationRepository interface {
	GetCredentialByAPIKey(ctx context.Context, apiKey string) (SmsAPICredential, error)
}

type smsAuthenticationRepository struct {
	db *gorm.DB
}

func NewSmsAuthentication(db *gorm.DB) SmsAuthenticationRepository {
	return &smsAuthenticationRepository{db: db}
}

func (r *smsAuthenticationRepository) GetCredentialByAPIKey(
	ctx context.Context,
	apiKey string,
) (SmsAPICredential, error) {
	if r.db == nil {
		return SmsAPICredential{}, ErrDatabaseUnavailable
	}

	var account model.SmsPlatformAccount
	if err := r.db.WithContext(ctx).
		Select("id", "api_key", "secret_key", "is_active").
		Where("api_key = ?", apiKey).
		First(&account).Error; err != nil {
		return SmsAPICredential{}, err
	}

	return SmsAPICredential{
		AccountID: account.ID,
		APIKey:    account.APIKey,
		SecretKey: account.SecretKey,
		IsActive:  account.IsActive,
	}, nil
}
