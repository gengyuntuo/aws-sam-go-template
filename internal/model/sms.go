package model

import "time"

// SmsPlatformAccount is a third-party SMS platform account (sms_platform_account).
type SmsPlatformAccount struct {
	ID          uint64    `json:"id" gorm:"primaryKey"`
	Application string    `json:"application" gorm:"size:128;uniqueIndex"`
	Account     string    `json:"account" gorm:"size:128;uniqueIndex"`
	Password    string    `json:"-" gorm:"size:128;not null"`
	APIKey      string    `json:"apiKey" gorm:"column:api_key;size:128;uniqueIndex:idx_sms_platform_account_api_key,where:api_key <> ''"`
	SecretKey   string    `json:"-" gorm:"column:secret_key;size:128"`
	IsActive    bool      `json:"isActive" gorm:"not null;default:true"`
	IPWhitelist string    `json:"ipWhitelist" gorm:"column:ip_whitelist;size:128;not null"`
	CreatedAt   time.Time `json:"createdAt" gorm:"not null"`
	UpdatedAt   time.Time `json:"updatedAt" gorm:"not null"`
}

func (SmsPlatformAccount) TableName() string {
	return "sms_platform_account"
}

// SmsTemplateConfig is an SMS template configuration (sms_template_config).
type SmsTemplateConfig struct {
	ID              uint64    `json:"id" gorm:"primaryKey"`
	PlatformAccount uint64    `json:"platformAccount" gorm:"not null;index"`
	SignID          string    `json:"signId" gorm:"column:sign_id;size:128;not null"`
	SignName        string    `json:"signName" gorm:"column:sign_name;size:128;not null"`
	PlatformID      string    `json:"platformId" gorm:"column:platform_id;size:128;not null"`
	Name            string    `json:"name" gorm:"size:128;not null"`
	Type            string    `json:"type" gorm:"size:32;not null"`
	Content         string    `json:"content" gorm:"size:1024;not null"`
	IsActive        bool      `json:"isActive" gorm:"not null;default:true"`
	CreatedAt       time.Time `json:"createdAt" gorm:"not null"`
	UpdatedAt       time.Time `json:"updatedAt" gorm:"not null"`
}

func (SmsTemplateConfig) TableName() string {
	return "sms_template_config"
}
