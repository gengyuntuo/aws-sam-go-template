package service

import (
	"context"

	"aws-sam-gin/internal/model"
	"aws-sam-gin/internal/repository"
)

type CreateUserInput struct {
	WWID     string
	Name     string
	Email    string
	IsActive bool
}

type UpdateUserInput struct {
	WWID     string
	Name     string
	Email    string
	IsActive bool
}

type UserService interface {
	Create(ctx context.Context, input CreateUserInput) (*model.User, error)
	List(ctx context.Context) ([]model.User, error)
	GetByID(ctx context.Context, id uint64) (*model.User, error)
	Update(ctx context.Context, id uint64, input UpdateUserInput) (*model.User, error)
	Delete(ctx context.Context, id uint64) error
}

type userService struct {
	users repository.UserRepository
}

func NewUser(users repository.UserRepository) UserService {
	return &userService{users: users}
}

func (s *userService) Create(ctx context.Context, input CreateUserInput) (*model.User, error) {
	user := &model.User{WWID: input.WWID, Name: input.Name, Email: input.Email, IsActive: input.IsActive}
	if err := s.users.Create(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *userService) List(ctx context.Context) ([]model.User, error) {
	return s.users.List(ctx)
}

func (s *userService) GetByID(ctx context.Context, id uint64) (*model.User, error) {
	return s.users.GetByID(ctx, id)
}

func (s *userService) Update(
	ctx context.Context,
	id uint64,
	input UpdateUserInput,
) (*model.User, error) {
	user, err := s.users.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	user.WWID = input.WWID
	user.Name = input.Name
	user.Email = input.Email
	user.IsActive = input.IsActive
	if err := s.users.Update(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *userService) Delete(ctx context.Context, id uint64) error {
	return s.users.Delete(ctx, id)
}
