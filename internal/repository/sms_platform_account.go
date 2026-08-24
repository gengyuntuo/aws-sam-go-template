package repository

import (
	"context"

	"aws-sam-gin/internal/model"

	"gorm.io/gorm"
)

type SmsPlatformAccountRepository interface {
	Create(ctx context.Context, account *model.SmsPlatformAccount) error
	List(ctx context.Context) ([]model.SmsPlatformAccount, error)
	GetByID(ctx context.Context, id uint64) (*model.SmsPlatformAccount, error)
	Update(ctx context.Context, account *model.SmsPlatformAccount) error
	Delete(ctx context.Context, id uint64) error
}

type smsPlatformAccountRepository struct {
	db *gorm.DB
}

func NewSmsPlatformAccount(db *gorm.DB) SmsPlatformAccountRepository {
	return &smsPlatformAccountRepository{db: db}
}

func (r *smsPlatformAccountRepository) Create(ctx context.Context, account *model.SmsPlatformAccount) error {
	if r.db == nil {
		return ErrDatabaseUnavailable
	}
	return r.db.WithContext(ctx).Create(account).Error
}

func (r *smsPlatformAccountRepository) List(ctx context.Context) ([]model.SmsPlatformAccount, error) {
	if r.db == nil {
		return nil, ErrDatabaseUnavailable
	}

	accounts := make([]model.SmsPlatformAccount, 0)
	if err := r.db.WithContext(ctx).Order("id ASC").Find(&accounts).Error; err != nil {
		return nil, err
	}
	return accounts, nil
}

func (r *smsPlatformAccountRepository) GetByID(ctx context.Context, id uint64) (*model.SmsPlatformAccount, error) {
	if r.db == nil {
		return nil, ErrDatabaseUnavailable
	}

	var account model.SmsPlatformAccount
	if err := r.db.WithContext(ctx).First(&account, id).Error; err != nil {
		return nil, err
	}
	return &account, nil
}

func (r *smsPlatformAccountRepository) Update(ctx context.Context, account *model.SmsPlatformAccount) error {
	if r.db == nil {
		return ErrDatabaseUnavailable
	}
	return r.db.WithContext(ctx).Save(account).Error
}

func (r *smsPlatformAccountRepository) Delete(ctx context.Context, id uint64) error {
	if r.db == nil {
		return ErrDatabaseUnavailable
	}

	result := r.db.WithContext(ctx).Delete(&model.SmsPlatformAccount{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
