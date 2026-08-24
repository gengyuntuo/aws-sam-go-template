package dto

import (
	"time"

	"aws-sam-gin/internal/model"
)

type SmsTemplateConfigRequest struct {
	PlatformAccount uint64 `json:"platformAccount" binding:"required" example:"1"`
	SignID          string `json:"signId" binding:"required,max=128" example:"8c9a109fffcb4af58bbea3edbb5c63b5"`
	SignName        string `json:"signName" binding:"required,max=128" example:"公司签名"`
	PlatformID      string `json:"platformId" binding:"required,max=128" example:"293fd3aa96f411f18c4d0c42a1e809fa"`
	Name            string `json:"name" binding:"required,max=128" example:"ptTestNew-PT2-AlertMergeTask"`
	Type            string `json:"type" binding:"required,max=32" example:"通知"`
	Content         string `json:"content" binding:"required,max=1024" example:"您有一条新的告警"`
	IsActive        bool   `json:"isActive" example:"true"`
}

type SmsTemplateConfigResponse struct {
	ID              uint64    `json:"id"`
	PlatformAccount uint64    `json:"platformAccount"`
	SignID          string    `json:"signId"`
	SignName        string    `json:"signName"`
	PlatformID      string    `json:"platformId"`
	Name            string    `json:"name"`
	Type            string    `json:"type"`
	Content         string    `json:"content"`
	IsActive        bool      `json:"isActive"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

func NewSmsTemplateConfigResponse(template model.SmsTemplateConfig) SmsTemplateConfigResponse {
	return SmsTemplateConfigResponse{
		ID:              template.ID,
		PlatformAccount: template.PlatformAccount,
		SignID:          template.SignID,
		SignName:        template.SignName,
		PlatformID:      template.PlatformID,
		Name:            template.Name,
		Type:            template.Type,
		Content:         template.Content,
		IsActive:        template.IsActive,
		CreatedAt:       template.CreatedAt,
		UpdatedAt:       template.UpdatedAt,
	}
}

func NewSmsTemplateConfigListResponse(templates []model.SmsTemplateConfig) []SmsTemplateConfigResponse {
	response := make([]SmsTemplateConfigResponse, len(templates))
	for i, template := range templates {
		response[i] = NewSmsTemplateConfigResponse(template)
	}
	return response
}

type SmsTemplateConfigResponseDoc = Response[SmsTemplateConfigResponse]
type SmsTemplateConfigListResponseDoc = Response[[]SmsTemplateConfigResponse]
