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

type SmsPlatformAccount struct {
	accounts service.SmsPlatformAccountService
}

func NewSmsPlatformAccount(accounts service.SmsPlatformAccountService) *SmsPlatformAccount {
	return &SmsPlatformAccount{accounts: accounts}
}

// Create godoc
//
//	@Summary		创建短信平台账号
//	@Description	创建一个第三方短信平台账号，application 与 account 不可重复。
//	@Tags			短信平台账号
//	@Accept			json
//	@Produce		json
//	@Param			account	body		dto.SmsPlatformAccountRequest	true	"短信平台账号"
//
// @Success		200		{object}	dto.SmsPlatformAccountResponseDoc
// @Failure		400		{object}	dto.ErrorResponseDoc
// @Failure		409		{object}	dto.ErrorResponseDoc
// @Failure		500		{object}	dto.ErrorResponseDoc
// @Failure		503		{object}	dto.ErrorResponseDoc
//
//	@Router			/api/v1/sms/platform-accounts [post]
func (h *SmsPlatformAccount) Create(c *gin.Context) {
	var request dto.SmsPlatformAccountRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		dto.Fail(c, http.StatusBadRequest, 1, "invalid request body")
		return
	}

	account, err := h.accounts.Create(c.Request.Context(), service.CreateSmsPlatformAccountInput{
		Application: request.Application,
		Account:     request.Account,
		Password:    request.Password,
		IsActive:    request.IsActive,
		IPWhitelist: request.IPWhitelist,
	})
	if err != nil {
		writeSmsPlatformAccountError(c, err)
		return
	}

	dto.Success(c, dto.NewSmsPlatformAccountResponse(*account))
}

// List godoc
//
//	@Summary		查询短信平台账号列表
//	@Description	返回所有短信平台账号，按 ID 升序。
//	@Tags			短信平台账号
//	@Produce		json
//
// @Success		200		{object}	dto.SmsPlatformAccountListResponseDoc
// @Failure		500		{object}	dto.ErrorResponseDoc
// @Failure		503		{object}	dto.ErrorResponseDoc
//
//	@Router			/api/v1/sms/platform-accounts [get]
func (h *SmsPlatformAccount) List(c *gin.Context) {
	accounts, err := h.accounts.List(c.Request.Context())
	if err != nil {
		writeSmsPlatformAccountError(c, err)
		return
	}
	dto.Success(c, dto.NewSmsPlatformAccountListResponse(accounts))
}

// Get godoc
//
//	@Summary		查询短信平台账号
//	@Description	根据 ID 查询短信平台账号。
//	@Tags			短信平台账号
//	@Produce		json
//	@Param			id	path		int	true	"短信平台账号 ID"
//
// @Success		200		{object}	dto.SmsPlatformAccountResponseDoc
// @Failure		400		{object}	dto.ErrorResponseDoc
// @Failure		404		{object}	dto.ErrorResponseDoc
// @Failure		500		{object}	dto.ErrorResponseDoc
// @Failure		503		{object}	dto.ErrorResponseDoc
//
//	@Router			/api/v1/sms/platform-accounts/{id} [get]
func (h *SmsPlatformAccount) Get(c *gin.Context) {
	id, ok := smsID(c)
	if !ok {
		return
	}

	account, err := h.accounts.GetByID(c.Request.Context(), id)
	if err != nil {
		writeSmsPlatformAccountError(c, err)
		return
	}
	dto.Success(c, dto.NewSmsPlatformAccountResponse(*account))
}

// Update godoc
//
//	@Summary		更新短信平台账号
//	@Description	根据 ID 更新短信平台账号，password 为空时保持不变。
//	@Tags			短信平台账号
//	@Accept			json
//	@Produce		json
//	@Param			id		path		int								true	"短信平台账号 ID"
//	@Param			account	body		dto.SmsPlatformAccountRequest	true	"短信平台账号"
//
// @Success		200		{object}	dto.SmsPlatformAccountResponseDoc
// @Failure		400		{object}	dto.ErrorResponseDoc
// @Failure		404		{object}	dto.ErrorResponseDoc
// @Failure		409		{object}	dto.ErrorResponseDoc
// @Failure		500		{object}	dto.ErrorResponseDoc
// @Failure		503		{object}	dto.ErrorResponseDoc
//
//	@Router			/api/v1/sms/platform-accounts/{id} [put]
func (h *SmsPlatformAccount) Update(c *gin.Context) {
	id, ok := smsID(c)
	if !ok {
		return
	}

	var request dto.SmsPlatformAccountRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		dto.Fail(c, http.StatusBadRequest, 1, "invalid request body")
		return
	}

	account, err := h.accounts.Update(c.Request.Context(), id, service.UpdateSmsPlatformAccountInput{
		Application: request.Application,
		Account:     request.Account,
		Password:    request.Password,
		IsActive:    request.IsActive,
		IPWhitelist: request.IPWhitelist,
	})
	if err != nil {
		writeSmsPlatformAccountError(c, err)
		return
	}
	dto.Success(c, dto.NewSmsPlatformAccountResponse(*account))
}

// Delete godoc
//
//	@Summary		删除短信平台账号
//	@Description	根据 ID 删除短信平台账号。
//	@Tags			短信平台账号
//	@Param			id	path		int	true	"短信平台账号 ID"
//
// @Success		200		{object}	dto.ErrorResponseDoc
// @Failure		400		{object}	dto.ErrorResponseDoc
// @Failure		404		{object}	dto.ErrorResponseDoc
// @Failure		500		{object}	dto.ErrorResponseDoc
// @Failure		503		{object}	dto.ErrorResponseDoc
//
//	@Router			/api/v1/sms/platform-accounts/{id} [delete]
func (h *SmsPlatformAccount) Delete(c *gin.Context) {
	id, ok := smsID(c)
	if !ok {
		return
	}

	if err := h.accounts.Delete(c.Request.Context(), id); err != nil {
		writeSmsPlatformAccountError(c, err)
		return
	}
	dto.Success[any](c, nil)
}

func smsID(c *gin.Context) (uint64, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		dto.Fail(c, http.StatusBadRequest, 1, "invalid id")
		return 0, false
	}
	return id, true
}

func writeSmsPlatformAccountError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		dto.Fail(c, http.StatusNotFound, 1, "sms platform account not found")
	case errors.Is(err, gorm.ErrDuplicatedKey):
		dto.Fail(c, http.StatusConflict, 1, "application or account already exists")
	case errors.Is(err, repository.ErrDatabaseUnavailable):
		dto.Fail(c, http.StatusServiceUnavailable, 1, "database unavailable")
	default:
		dto.Fail(c, http.StatusInternalServerError, 1, "internal server error")
	}
}
