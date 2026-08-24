package dto

import (
	"time"

	"aws-sam-gin/internal/model"
)

type SmsPlatformAccountRequest struct {
	Application string `json:"application" binding:"required,max=128" example:"alert-platform"`
	Account     string `json:"account" binding:"required,max=128" example:"acme"`
	Password    string `json:"password" binding:"required,max=128" example:"s3cret"`
	IsActive    bool   `json:"isActive" example:"true"`
	IPWhitelist string `json:"ipWhitelist" binding:"omitempty,max=128" example:"10.0.0.1,10.0.0.2"`
}

type SmsPlatformAccountResponse struct {
	ID          uint64    `json:"id"`
	Application string    `json:"application"`
	Account     string    `json:"account"`
	IsActive    bool      `json:"isActive"`
	IPWhitelist string    `json:"ipWhitelist"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

func NewSmsPlatformAccountResponse(account model.SmsPlatformAccount) SmsPlatformAccountResponse {
	return SmsPlatformAccountResponse{
		ID:          account.ID,
		Application: account.Application,
		Account:     account.Account,
		IsActive:    account.IsActive,
		IPWhitelist: account.IPWhitelist,
		CreatedAt:   account.CreatedAt,
		UpdatedAt:   account.UpdatedAt,
	}
}

func NewSmsPlatformAccountListResponse(accounts []model.SmsPlatformAccount) []SmsPlatformAccountResponse {
	response := make([]SmsPlatformAccountResponse, len(accounts))
	for i, account := range accounts {
		response[i] = NewSmsPlatformAccountResponse(account)
	}
	return response
}

type SmsPlatformAccountResponseDoc = Response[SmsPlatformAccountResponse]
type SmsPlatformAccountListResponseDoc = Response[[]SmsPlatformAccountResponse]
