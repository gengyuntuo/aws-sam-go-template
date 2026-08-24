package handler

import (
	"errors"
	"net/http"

	"aws-sam-gin/internal/dto"
	"aws-sam-gin/internal/repository"
	"aws-sam-gin/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type SmsTemplateConfig struct {
	templates service.SmsTemplateConfigService
}

func NewSmsTemplateConfig(templates service.SmsTemplateConfigService) *SmsTemplateConfig {
	return &SmsTemplateConfig{templates: templates}
}

// Create godoc
//
//	@Summary		创建短信模板配置
//	@Description	创建一条短信模板配置，platformAccount 关联短信平台账号。
//	@Tags			短信模板配置
//	@Accept			json
//	@Produce		json
//	@Param			template	body		dto.SmsTemplateConfigRequest	true	"短信模板配置"
//
// @Success		200		{object}	dto.SmsTemplateConfigResponseDoc
// @Failure		400		{object}	dto.ErrorResponseDoc
// @Failure		500		{object}	dto.ErrorResponseDoc
// @Failure		503		{object}	dto.ErrorResponseDoc
//
//	@Router			/api/v1/sms/template-configs [post]
func (h *SmsTemplateConfig) Create(c *gin.Context) {
	var request dto.SmsTemplateConfigRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		dto.Fail(c, http.StatusBadRequest, 1, "invalid request body")
		return
	}

	template, err := h.templates.Create(c.Request.Context(), service.CreateSmsTemplateConfigInput{
		PlatformAccount: request.PlatformAccount,
		SignID:          request.SignID,
		SignName:        request.SignName,
		PlatformID:      request.PlatformID,
		Name:            request.Name,
		Type:            request.Type,
		Content:         request.Content,
		IsActive:        request.IsActive,
	})
	if err != nil {
		writeSmsTemplateConfigError(c, err)
		return
	}

	dto.Success(c, dto.NewSmsTemplateConfigResponse(*template))
}

// List godoc
//
//	@Summary		查询短信模板配置列表
//	@Description	返回所有短信模板配置，按 ID 升序。
//	@Tags			短信模板配置
//	@Produce		json
//
// @Success		200		{object}	dto.SmsTemplateConfigListResponseDoc
// @Failure		500		{object}	dto.ErrorResponseDoc
// @Failure		503		{object}	dto.ErrorResponseDoc
//
//	@Router			/api/v1/sms/template-configs [get]
func (h *SmsTemplateConfig) List(c *gin.Context) {
	templates, err := h.templates.List(c.Request.Context())
	if err != nil {
		writeSmsTemplateConfigError(c, err)
		return
	}
	dto.Success(c, dto.NewSmsTemplateConfigListResponse(templates))
}

// Get godoc
//
//	@Summary		查询短信模板配置
//	@Description	根据 ID 查询短信模板配置。
//	@Tags			短信模板配置
//	@Produce		json
//	@Param			id	path		int	true	"短信模板配置 ID"
//
// @Success		200		{object}	dto.SmsTemplateConfigResponseDoc
// @Failure		400		{object}	dto.ErrorResponseDoc
// @Failure		404		{object}	dto.ErrorResponseDoc
// @Failure		500		{object}	dto.ErrorResponseDoc
// @Failure		503		{object}	dto.ErrorResponseDoc
//
//	@Router			/api/v1/sms/template-configs/{id} [get]
func (h *SmsTemplateConfig) Get(c *gin.Context) {
	id, ok := smsID(c)
	if !ok {
		return
	}

	template, err := h.templates.GetByID(c.Request.Context(), id)
	if err != nil {
		writeSmsTemplateConfigError(c, err)
		return
	}
	dto.Success(c, dto.NewSmsTemplateConfigResponse(*template))
}

// Update godoc
//
//	@Summary		更新短信模板配置
//	@Description	根据 ID 更新短信模板配置。
//	@Tags			短信模板配置
//	@Accept			json
//	@Produce		json
//	@Param			id			path		int								true	"短信模板配置 ID"
//	@Param			template	body		dto.SmsTemplateConfigRequest	true	"短信模板配置"
//
// @Success		200		{object}	dto.SmsTemplateConfigResponseDoc
// @Failure		400		{object}	dto.ErrorResponseDoc
// @Failure		404		{object}	dto.ErrorResponseDoc
// @Failure		500		{object}	dto.ErrorResponseDoc
// @Failure		503		{object}	dto.ErrorResponseDoc
//
//	@Router			/api/v1/sms/template-configs/{id} [put]
func (h *SmsTemplateConfig) Update(c *gin.Context) {
	id, ok := smsID(c)
	if !ok {
		return
	}

	var request dto.SmsTemplateConfigRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		dto.Fail(c, http.StatusBadRequest, 1, "invalid request body")
		return
	}

	template, err := h.templates.Update(c.Request.Context(), id, service.UpdateSmsTemplateConfigInput{
		PlatformAccount: request.PlatformAccount,
		SignID:          request.SignID,
		SignName:        request.SignName,
		PlatformID:      request.PlatformID,
		Name:            request.Name,
		Type:            request.Type,
		Content:         request.Content,
		IsActive:        request.IsActive,
	})
	if err != nil {
		writeSmsTemplateConfigError(c, err)
		return
	}
	dto.Success(c, dto.NewSmsTemplateConfigResponse(*template))
}

// Delete godoc
//
//	@Summary		删除短信模板配置
//	@Description	根据 ID 删除短信模板配置。
//	@Tags			短信模板配置
//	@Param			id	path		int	true	"短信模板配置 ID"
//
// @Success		200		{object}	dto.ErrorResponseDoc
// @Failure		400		{object}	dto.ErrorResponseDoc
// @Failure		404		{object}	dto.ErrorResponseDoc
// @Failure		500		{object}	dto.ErrorResponseDoc
// @Failure		503		{object}	dto.ErrorResponseDoc
//
//	@Router			/api/v1/sms/template-configs/{id} [delete]
func (h *SmsTemplateConfig) Delete(c *gin.Context) {
	id, ok := smsID(c)
	if !ok {
		return
	}

	if err := h.templates.Delete(c.Request.Context(), id); err != nil {
		writeSmsTemplateConfigError(c, err)
		return
	}
	dto.Success[any](c, nil)
}

func writeSmsTemplateConfigError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		dto.Fail(c, http.StatusNotFound, 1, "sms template config not found")
	case errors.Is(err, repository.ErrDatabaseUnavailable):
		dto.Fail(c, http.StatusServiceUnavailable, 1, "database unavailable")
	default:
		dto.Fail(c, http.StatusInternalServerError, 1, "internal server error")
	}
}
