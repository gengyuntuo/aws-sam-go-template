package dto

// Callback message types pushed by the SMS platform.
const (
	SmsCallbackMsgTypeUplink         = "0"
	SmsCallbackMsgTypeDeliveryReport = "2"
)

// SmsCallbackTypeRequest is used to dispatch a shared callback URL on msgtype.
type SmsCallbackTypeRequest struct {
	MsgType string `form:"msgtype" binding:"required" example:"0"`
}

// SmsUplinkCallbackRequest is the uplink (MO) message pushed by the SMS platform.
type SmsUplinkCallbackRequest struct {
	MsgType     string `form:"msgtype" binding:"required,eq=0" example:"0"`
	Phone       string `form:"phone" binding:"required,max=32" example:"13400000000"`
	SubID       string `form:"subid" binding:"max=64" example:"1234"`
	Content     string `form:"content" binding:"required,max=1024" example:"用户回复内容"`
	ReceiveTime string `form:"receivetime" binding:"required,len=14,number" example:"20160101081220"`
}

// SmsDeliveryReportCallbackRequest is the delivery report pushed by the SMS platform.
type SmsDeliveryReportCallbackRequest struct {
	MsgType     string `form:"msgtype" binding:"required,eq=2" example:"2"`
	Phone       string `form:"phone" binding:"required,max=32" example:"13400000000"`
	RequestID   string `form:"reqid" binding:"required,max=64" example:"16011514475100000001"`
	ReceiveTime string `form:"receivetime" binding:"required,len=14,number" example:"20160101081220"`
	SendTime    string `form:"sendtime" binding:"required,len=14,number" example:"20160101081218"`
	State       string `form:"state" binding:"required,max=32" example:"0"`
}

// SmsCallbackResponse acknowledges an accepted callback.
type SmsCallbackResponse struct {
	MsgType string `json:"msgType" example:"0"`
	Phone   string `json:"phone" example:"13400000000"`
	// RequestID is only present for delivery reports.
	RequestID string `json:"requestId,omitempty" example:"16011514475100000001"`
	// State and StateMessage are only present for delivery reports.
	State        string `json:"state,omitempty" example:"0"`
	StateMessage string `json:"stateMessage,omitempty" example:"发送成功"`
	Delivered    *bool  `json:"delivered,omitempty" example:"true"`
}

type SmsCallbackResponseDoc = Response[SmsCallbackResponse]
