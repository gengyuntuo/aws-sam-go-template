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

type SmsSend struct {
	sender service.SmsSendService
}

func NewSmsSend(sender service.SmsSendService) *SmsSend {
	return &SmsSend{sender: sender}
}

// Batch godoc
//
//	@Summary		群发短信
//	@Description	使用相同模板变量向最多 100 个手机号发送相同内容。
//	@Tags			短信发送
//	@Accept			json
//	@Produce		json
//	@Param			X-Api-Key		header		string					true	"API Key 标识"
//	@Param			X-Timestamp		header		string					true	"UNIX 时间戳（秒）"
//	@Param			X-Nonce			header		string					true	"随机数，最长 32 位"
//	@Param			X-Signature		header		string					true	"HMAC-SHA256 签名"
//	@Param			request			body		dto.SmsBatchSendRequest	true	"群发短信请求"
//
// @Success		200		{object}	dto.SmsRequestIDResponseDoc
// @Failure		400		{object}	dto.ErrorResponseDoc
// @Failure		401		{object}	dto.ErrorResponseDoc
// @Failure		413		{object}	dto.ErrorResponseDoc
// @Failure		500		{object}	dto.ErrorResponseDoc
// @Failure		503		{object}	dto.ErrorResponseDoc
//
//	@Router			/api/v1/sms/messages/batch [post]
func (h *SmsSend) Batch(c *gin.Context) {
	headers, ok := smsRequestHeaders(c)
	if !ok {
		return
	}

	var request dto.SmsBatchSendRequest
	if err := c.ShouldBindJSON(&request); err != nil || request.Variables == nil {
		dto.Fail(c, http.StatusBadRequest, 1, "invalid request body")
		return
	}

	requestID, err := h.sender.SendBatch(c.Request.Context(), service.SmsBatchSendInput{
		Metadata:   smsRequestMetadata(headers),
		TemplateID: request.TemplateID,
		Variables:  request.Variables,
		Phones:     request.Phones,
	})
	if err != nil {
		writeSmsSendError(c, err)
		return
	}
	dto.Success(c, requestID)
}

// Personalized godoc
//
//	@Summary		点对点发送短信
//	@Description	使用同一模板，为最多 100 个手机号分别填充模板变量。
//	@Tags			短信发送
//	@Accept			json
//	@Produce		json
//	@Param			X-Api-Key		header		string							true	"API Key 标识"
//	@Param			X-Timestamp		header		string							true	"UNIX 时间戳（秒）"
//	@Param			X-Nonce			header		string							true	"随机数，最长 32 位"
//	@Param			X-Signature		header		string							true	"HMAC-SHA256 签名"
//	@Param			request			body		dto.SmsPersonalizedSendRequest	true	"点对点短信请求"
//
// @Success		200		{object}	dto.SmsRequestIDResponseDoc
// @Failure		400		{object}	dto.ErrorResponseDoc
// @Failure		401		{object}	dto.ErrorResponseDoc
// @Failure		413		{object}	dto.ErrorResponseDoc
// @Failure		500		{object}	dto.ErrorResponseDoc
// @Failure		503		{object}	dto.ErrorResponseDoc
//
//	@Router			/api/v1/sms/messages/personalized [post]
func (h *SmsSend) Personalized(c *gin.Context) {
	headers, ok := smsRequestHeaders(c)
	if !ok {
		return
	}

	var request dto.SmsPersonalizedSendRequest
	if err := c.ShouldBindJSON(&request); err != nil || personalizedVariablesMissing(request.Messages) {
		dto.Fail(c, http.StatusBadRequest, 1, "invalid request body")
		return
	}

	messages := make([]service.SmsPersonalizedMessage, len(request.Messages))
	for i, message := range request.Messages {
		messages[i] = service.SmsPersonalizedMessage{
			Variables: message.Variables,
			Phone:     message.Phone,
		}
	}

	requestID, err := h.sender.SendPersonalized(c.Request.Context(), service.SmsPersonalizedSendInput{
		Metadata:   smsRequestMetadata(headers),
		TemplateID: request.TemplateID,
		Messages:   messages,
	})
	if err != nil {
		writeSmsSendError(c, err)
		return
	}
	dto.Success(c, requestID)
}

// SendVerificationCode godoc
//
//	@Summary		发送验证码短信
//	@Description	生成并发送 6 位数字验证码；验证码业务逻辑将在 service 层后续实现。
//	@Tags			短信验证码
//	@Accept			json
//	@Produce		json
//	@Param			X-Api-Key		header		string									true	"API Key 标识"
//	@Param			X-Timestamp		header		string									true	"UNIX 时间戳（秒）"
//	@Param			X-Nonce			header		string									true	"随机数，最长 32 位"
//	@Param			X-Signature		header		string									true	"HMAC-SHA256 签名"
//	@Param			request			body		dto.SmsVerificationCodeSendRequest	true	"发送验证码请求"
//
// @Success		200		{object}	dto.SmsRequestIDResponseDoc
// @Failure		400		{object}	dto.ErrorResponseDoc
// @Failure		401		{object}	dto.ErrorResponseDoc
// @Failure		413		{object}	dto.ErrorResponseDoc
// @Failure		500		{object}	dto.ErrorResponseDoc
// @Failure		503		{object}	dto.ErrorResponseDoc
//
//	@Router			/api/v1/sms/verification-codes [post]
func (h *SmsSend) SendVerificationCode(c *gin.Context) {
	headers, ok := smsRequestHeaders(c)
	if !ok {
		return
	}

	var request dto.SmsVerificationCodeSendRequest
	if err := c.ShouldBindJSON(&request); err != nil || request.Variables == nil {
		dto.Fail(c, http.StatusBadRequest, 1, "invalid request body")
		return
	}

	requestID, err := h.sender.SendVerificationCode(c.Request.Context(), service.SmsVerificationCodeSendInput{
		Metadata:   smsRequestMetadata(headers),
		TemplateID: request.TemplateID,
		Variables:  request.Variables,
		Phone:      request.Phone,
	})
	if err != nil {
		writeSmsSendError(c, err)
		return
	}
	dto.Success(c, requestID)
}

// VerifyCode godoc
//
//	@Summary		验证短信验证码
//	@Description	验证手机号、模板与 6 位数字验证码；验证码业务逻辑将在 service 层后续实现。
//	@Tags			短信验证码
//	@Accept			json
//	@Produce		json
//	@Param			X-Api-Key		header		string									true	"API Key 标识"
//	@Param			X-Timestamp		header		string									true	"UNIX 时间戳（秒）"
//	@Param			X-Nonce			header		string									true	"随机数，最长 32 位"
//	@Param			X-Signature		header		string									true	"HMAC-SHA256 签名"
//	@Param			request			body		dto.SmsVerificationCodeVerifyRequest	true	"验证验证码请求"
//
// @Success		200		{object}	dto.SmsRequestIDResponseDoc
// @Failure		400		{object}	dto.ErrorResponseDoc
// @Failure		401		{object}	dto.ErrorResponseDoc
// @Failure		413		{object}	dto.ErrorResponseDoc
// @Failure		500		{object}	dto.ErrorResponseDoc
// @Failure		503		{object}	dto.ErrorResponseDoc
//
//	@Router			/api/v1/sms/verification-codes/verify [post]
func (h *SmsSend) VerifyCode(c *gin.Context) {
	headers, ok := smsRequestHeaders(c)
	if !ok {
		return
	}

	var request dto.SmsVerificationCodeVerifyRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		dto.Fail(c, http.StatusBadRequest, 1, "invalid request body")
		return
	}

	result, err := h.sender.VerifyCode(c.Request.Context(), service.SmsVerificationCodeVerifyInput{
		Metadata:   smsRequestMetadata(headers),
		TemplateID: request.TemplateID,
		Code:       request.Code,
		Phone:      request.Phone,
	})
	if err != nil {
		writeSmsSendError(c, err)
		return
	}
	dto.Success(c, result)
}

func smsRequestHeaders(c *gin.Context) (dto.SmsRequestHeaders, bool) {
	var headers dto.SmsRequestHeaders
	if err := c.ShouldBindHeader(&headers); err != nil {
		dto.Fail(c, http.StatusBadRequest, 1, "invalid request headers")
		return dto.SmsRequestHeaders{}, false
	}
	return headers, true
}

func smsRequestMetadata(headers dto.SmsRequestHeaders) service.SmsRequestMetadata {
	return service.SmsRequestMetadata{
		APIKey:    headers.APIKey,
		Timestamp: headers.Timestamp,
		Nonce:     headers.Nonce,
		Signature: headers.Signature,
	}
}

func personalizedVariablesMissing(messages []dto.SmsPersonalizedMessage) bool {
	for _, message := range messages {
		if message.Variables == nil {
			return true
		}
	}
	return false
}

func writeSmsSendError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		dto.Fail(c, http.StatusNotFound, 1, "SMS template not found")
	case errors.Is(err, repository.ErrDatabaseUnavailable):
		dto.Fail(c, http.StatusServiceUnavailable, 1, "database unavailable")
	case errors.Is(err, service.ErrSmsDeliveryUnavailable):
		dto.Fail(c, http.StatusServiceUnavailable, 1, "SMS delivery unavailable")
	default:
		dto.Fail(c, http.StatusInternalServerError, 1, "internal server error")
	}
}
