package handler

import (
	"errors"
	"net/http"
	"strconv"

	"aws-sam-gin/internal/dto"
	"aws-sam-gin/internal/repository"
	"aws-sam-gin/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type User struct {
	users service.UserService
}

func NewUser(users service.UserService) *User {
	return &User{users: users}
}

// Create godoc
//
//	@Summary		创建用户
//	@Description	创建一个新用户，邮箱不可重复。
//	@Tags			用户
//	@Accept			json
//	@Produce		json
//	@Param			user	body		dto.UserRequest	true	"用户信息"
//
// @Success		200		{object}	dto.UserResponseDoc
// @Failure		400		{object}	dto.ErrorResponseDoc
// @Failure		409		{object}	dto.ErrorResponseDoc
// @Failure		500		{object}	dto.ErrorResponseDoc
// @Failure		503		{object}	dto.ErrorResponseDoc
//
//	@Router			/api/v1/users [post]
func (h *User) Create(c *gin.Context) {
	var request dto.UserRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		dto.Fail(c, http.StatusBadRequest, 1, "invalid request body")
		return
	}

	user, err := h.users.Create(c.Request.Context(), service.CreateUserInput{
		WWID:     request.WWID,
		Name:     request.Name,
		Email:    request.Email,
		IsActive: request.IsActive,
	})
	if err != nil {
		writeUserError(c, err)
		return
	}

	dto.Success(c, dto.NewUserResponse(*user))
}

// List godoc
//
//	@Summary		查询用户列表
//	@Description	返回所有未删除的用户。
//	@Tags			用户
//	@Produce		json
//
// @Success		200		{object}	dto.UserListResponseDoc
// @Failure		500		{object}	dto.ErrorResponseDoc
// @Failure		503		{object}	dto.ErrorResponseDoc
//
//	@Router			/api/v1/users [get]
func (h *User) List(c *gin.Context) {
	users, err := h.users.List(c.Request.Context())
	if err != nil {
		writeUserError(c, err)
		return
	}
	dto.Success(c, dto.NewUserListResponse(users))
}

// Get godoc
//
//	@Summary		查询用户
//	@Description	根据用户 ID 查询用户。
//	@Tags			用户
//	@Produce		json
//	@Param			id	path		int	true	"用户 ID"
//
// @Success		200		{object}	dto.UserResponseDoc
// @Failure		400		{object}	dto.ErrorResponseDoc
// @Failure		404		{object}	dto.ErrorResponseDoc
// @Failure		500		{object}	dto.ErrorResponseDoc
// @Failure		503		{object}	dto.ErrorResponseDoc
//
//	@Router			/api/v1/users/{id} [get]
func (h *User) Get(c *gin.Context) {
	id, ok := userID(c)
	if !ok {
		return
	}

	user, err := h.users.GetByID(c.Request.Context(), id)
	if err != nil {
		writeUserError(c, err)
		return
	}
	dto.Success(c, dto.NewUserResponse(*user))
}

// Update godoc
//
//	@Summary		更新用户
//	@Description	根据用户 ID 更新姓名和邮箱。
//	@Tags			用户
//	@Accept			json
//	@Produce		json
//	@Param			id		path		int				true	"用户 ID"
//	@Param			user	body		dto.UserRequest	true	"用户信息"
//
// @Success		200		{object}	dto.UserResponseDoc
// @Failure		400		{object}	dto.ErrorResponseDoc
// @Failure		404		{object}	dto.ErrorResponseDoc
// @Failure		409		{object}	dto.ErrorResponseDoc
// @Failure		500		{object}	dto.ErrorResponseDoc
// @Failure		503		{object}	dto.ErrorResponseDoc
//
//	@Router			/api/v1/users/{id} [put]
func (h *User) Update(c *gin.Context) {
	id, ok := userID(c)
	if !ok {
		return
	}

	var request dto.UserRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		dto.Fail(c, http.StatusBadRequest, 1, "invalid request body")
		return
	}

	user, err := h.users.Update(c.Request.Context(), id, service.UpdateUserInput{
		WWID:     request.WWID,
		Name:     request.Name,
		Email:    request.Email,
		IsActive: request.IsActive,
	})
	if err != nil {
		writeUserError(c, err)
		return
	}
	dto.Success(c, dto.NewUserResponse(*user))
}

// Delete godoc
//
//	@Summary		删除用户
//	@Description	根据用户 ID 软删除用户。
//	@Tags			用户
//	@Param			id	path		int	true	"用户 ID"
//
// @Success		200		{object}	dto.ErrorResponseDoc
// @Failure		400		{object}	dto.ErrorResponseDoc
// @Failure		404		{object}	dto.ErrorResponseDoc
// @Failure		500		{object}	dto.ErrorResponseDoc
// @Failure		503		{object}	dto.ErrorResponseDoc
//
//	@Router			/api/v1/users/{id} [delete]
func (h *User) Delete(c *gin.Context) {
	id, ok := userID(c)
	if !ok {
		return
	}

	if err := h.users.Delete(c.Request.Context(), id); err != nil {
		writeUserError(c, err)
		return
	}
	dto.Success[any](c, nil)
}

func userID(c *gin.Context) (uint64, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		dto.Fail(c, http.StatusBadRequest, 1, "invalid user id")
		return 0, false
	}
	return id, true
}

func writeUserError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		dto.Fail(c, http.StatusNotFound, 1, "user not found")
	case errors.Is(err, gorm.ErrDuplicatedKey):
		dto.Fail(c, http.StatusConflict, 1, "wwid or email already exists")
	case errors.Is(err, repository.ErrDatabaseUnavailable):
		dto.Fail(c, http.StatusServiceUnavailable, 1, "database unavailable")
	default:
		dto.Fail(c, http.StatusInternalServerError, 1, "internal server error")
	}
}
