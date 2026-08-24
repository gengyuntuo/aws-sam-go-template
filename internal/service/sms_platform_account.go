package service

import (
	"context"

	"aws-sam-gin/internal/model"
	"aws-sam-gin/internal/repository"
)

type CreateSmsPlatformAccountInput struct {
	Application string
	Account     string
	Password    string
	IsActive    bool
	IPWhitelist string
}

type UpdateSmsPlatformAccountInput struct {
	Application string
	Account     string
	Password    string
	IsActive    bool
	IPWhitelist string
}

type SmsPlatformAccountService interface {
	Create(ctx context.Context, input CreateSmsPlatformAccountInput) (*model.SmsPlatformAccount, error)
	List(ctx context.Context) ([]model.SmsPlatformAccount, error)
	GetByID(ctx context.Context, id uint64) (*model.SmsPlatformAccount, error)
	Update(ctx context.Context, id uint64, input UpdateSmsPlatformAccountInput) (*model.SmsPlatformAccount, error)
	Delete(ctx context.Context, id uint64) error
}

type smsPlatformAccountService struct {
	accounts repository.SmsPlatformAccountRepository
}

func NewSmsPlatformAccount(accounts repository.SmsPlatformAccountRepository) SmsPlatformAccountService {
	return &smsPlatformAccountService{accounts: accounts}
}

func (s *smsPlatformAccountService) Create(ctx context.Context, input CreateSmsPlatformAccountInput) (*model.SmsPlatformAccount, error) {
	account := &model.SmsPlatformAccount{
		Application: input.Application,
		Account:     input.Account,
		Password:    input.Password,
		IsActive:    input.IsActive,
		IPWhitelist: input.IPWhitelist,
	}
	if err := s.accounts.Create(ctx, account); err != nil {
		return nil, err
	}
	return account, nil
}

func (s *smsPlatformAccountService) List(ctx context.Context) ([]model.SmsPlatformAccount, error) {
	return s.accounts.List(ctx)
}

func (s *smsPlatformAccountService) GetByID(ctx context.Context, id uint64) (*model.SmsPlatformAccount, error) {
	return s.accounts.GetByID(ctx, id)
}

func (s *smsPlatformAccountService) Update(
	ctx context.Context,
	id uint64,
	input UpdateSmsPlatformAccountInput,
) (*model.SmsPlatformAccount, error) {
	account, err := s.accounts.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	account.Application = input.Application
	account.Account = input.Account
	if input.Password != "" {
		account.Password = input.Password
	}
	account.IsActive = input.IsActive
	account.IPWhitelist = input.IPWhitelist
	if err := s.accounts.Update(ctx, account); err != nil {
		return nil, err
	}
	return account, nil
}

func (s *smsPlatformAccountService) Delete(ctx context.Context, id uint64) error {
	return s.accounts.Delete(ctx, id)
}
