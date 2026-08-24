package handler

import (
	"net/http"
	"time"

	"aws-sam-gin/internal/dto"
	"aws-sam-gin/internal/service"
	"aws-sam-gin/internal/sms/provider/yuexin"

	"github.com/gin-gonic/gin"
)

type SmsCallback struct {
	callbacks service.SmsCallbackService
}

func NewSmsCallback(callbacks service.SmsCallbackService) *SmsCallback {
	return &SmsCallback{callbacks: callbacks}
}

// Receive godoc
//
//	@Summary		接收上行消息或状态报告
//	@Description	短信平台回调入口，按 msgtype 分发：0 为上行消息，2 为状态报告。参数可通过 query string 或表单提交。
//	@Tags			短信回调
//	@Accept			x-www-form-urlencoded
//	@Produce		json
//	@Param			msgtype		query		string	true	"消息类型：0 上行消息，2 状态报告"	Enums(0, 2)
//	@Param			phone		query		string	true	"手机号"
//	@Param			subid		query		string	false	"扩展号（上行消息）"
//	@Param			content		query		string	false	"上行短信内容（上行消息）"
//	@Param			reqid		query		string	false	"发送批次 ID（状态报告）"
//	@Param			sendtime	query		string	false	"短信下发时间 yyyyMMddHHmmss（状态报告）"
//	@Param			state		query		string	false	"状态报告码（状态报告）"
//	@Param			receivetime	query		string	true	"接收时间 yyyyMMddHHmmss"
//
// @Success		200		{object}	dto.SmsCallbackResponseDoc
// @Failure		400		{object}	dto.ErrorResponseDoc
// @Failure		500		{object}	dto.ErrorResponseDoc
//
//	@Router			/api/v1/sms/callback [get]
func (h *SmsCallback) Receive(c *gin.Context) {
	var request dto.SmsCallbackTypeRequest
	if err := c.ShouldBind(&request); err != nil {
		dto.Fail(c, http.StatusBadRequest, 1, "invalid callback parameters")
		return
	}

	switch request.MsgType {
	case dto.SmsCallbackMsgTypeUplink:
		h.Uplink(c)
	case dto.SmsCallbackMsgTypeDeliveryReport:
		h.DeliveryReport(c)
	default:
		dto.Fail(c, http.StatusBadRequest, 1, "unsupported msgtype")
	}
}

// Uplink godoc
//
//	@Summary		接收上行消息
//	@Description	接收短信平台推送的上行（MO）消息，msgtype 固定为 0。
//	@Tags			短信回调
//	@Accept			x-www-form-urlencoded
//	@Produce		json
//	@Param			msgtype		query		string	true	"消息类型，固定为 0"
//	@Param			phone		query		string	true	"手机号"
//	@Param			subid		query		string	false	"扩展号"
//	@Param			content		query		string	true	"上行短信内容"
//	@Param			receivetime	query		string	true	"上行消息接收时间 yyyyMMddHHmmss"
//
// @Success		200		{object}	dto.SmsCallbackResponseDoc
// @Failure		400		{object}	dto.ErrorResponseDoc
// @Failure		500		{object}	dto.ErrorResponseDoc
//
//	@Router			/api/v1/sms/callback/uplink [get]
func (h *SmsCallback) Uplink(c *gin.Context) {
	var request dto.SmsUplinkCallbackRequest
	if err := c.ShouldBind(&request); err != nil {
		dto.Fail(c, http.StatusBadRequest, 1, "invalid uplink callback parameters")
		return
	}

	receiveTime, ok := parseSmsCallbackTime(c, request.ReceiveTime, "receivetime")
	if !ok {
		return
	}

	if err := h.callbacks.HandleUplink(c.Request.Context(), service.SmsUplinkMessage{
		Phone:       request.Phone,
		SubID:       request.SubID,
		Content:     request.Content,
		ReceiveTime: receiveTime,
	}); err != nil {
		dto.Fail(c, http.StatusInternalServerError, 1, "internal server error")
		return
	}

	dto.Success(c, dto.SmsCallbackResponse{
		MsgType: request.MsgType,
		Phone:   request.Phone,
	})
}

// DeliveryReport godoc
//
//	@Summary		接收状态报告
//	@Description	接收短信平台推送的状态报告，msgtype 固定为 2。需按 reqid 与 phone 匹配下行消息。
//	@Tags			短信回调
//	@Accept			x-www-form-urlencoded
//	@Produce		json
//	@Param			msgtype		query		string	true	"消息类型，固定为 2"
//	@Param			phone		query		string	true	"手机号"
//	@Param			reqid		query		string	true	"发送批次 ID"
//	@Param			receivetime	query		string	true	"状态报告接收时间 yyyyMMddHHmmss"
//	@Param			sendtime	query		string	true	"短信下发时间 yyyyMMddHHmmss"
//	@Param			state		query		string	true	"状态报告码，0 为发送成功"
//
// @Success		200		{object}	dto.SmsCallbackResponseDoc
// @Failure		400		{object}	dto.ErrorResponseDoc
// @Failure		500		{object}	dto.ErrorResponseDoc
//
//	@Router			/api/v1/sms/callback/report [get]
func (h *SmsCallback) DeliveryReport(c *gin.Context) {
	var request dto.SmsDeliveryReportCallbackRequest
	if err := c.ShouldBind(&request); err != nil {
		dto.Fail(c, http.StatusBadRequest, 1, "invalid delivery report callback parameters")
		return
	}

	receiveTime, ok := parseSmsCallbackTime(c, request.ReceiveTime, "receivetime")
	if !ok {
		return
	}
	sendTime, ok := parseSmsCallbackTime(c, request.SendTime, "sendtime")
	if !ok {
		return
	}

	delivered := yuexin.IsDelivered(request.State)
	if err := h.callbacks.HandleDeliveryReport(c.Request.Context(), service.SmsDeliveryReport{
		Phone:        request.Phone,
		RequestID:    request.RequestID,
		ReceiveTime:  receiveTime,
		SendTime:     sendTime,
		State:        request.State,
		StateMessage: yuexin.StateMessage(request.State),
		Delivered:    delivered,
	}); err != nil {
		dto.Fail(c, http.StatusInternalServerError, 1, "internal server error")
		return
	}

	dto.Success(c, dto.SmsCallbackResponse{
		MsgType:      request.MsgType,
		Phone:        request.Phone,
		RequestID:    request.RequestID,
		State:        request.State,
		StateMessage: yuexin.StateMessage(request.State),
		Delivered:    &delivered,
	})
}

func parseSmsCallbackTime(c *gin.Context, value string, field string) (time.Time, bool) {
	parsed, err := time.ParseInLocation(service.SmsCallbackTimeLayout, value, time.Local)
	if err != nil {
		dto.Fail(c, http.StatusBadRequest, 1, "invalid "+field)
		return time.Time{}, false
	}
	return parsed, true
}
