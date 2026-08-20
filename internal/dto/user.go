package dto

import (
	"time"

	"aws-sam-gin/internal/model"
)

type UserRequest struct {
	Name  string `json:"name" binding:"required,max=100"`
	Email string `json:"email" binding:"required,email,max=255"`
}

type UserResponse struct {
	ID        uint64    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func NewUserResponse(user model.User) UserResponse {
	return UserResponse{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}

func NewUserListResponse(users []model.User) []UserResponse {
	response := make([]UserResponse, len(users))
	for i, user := range users {
		response[i] = NewUserResponse(user)
	}
	return response
}

type UserResponseDoc = Response[UserResponse]
type UserListResponseDoc = Response[[]UserResponse]
type ErrorResponseDoc = Response[any]
