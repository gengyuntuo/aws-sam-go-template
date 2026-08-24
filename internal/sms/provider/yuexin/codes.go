package yuexin

// Submission response codes (ReqCode) returned by the Yuexin API.
const (
	ReqCodeSuccess           = "00"
	ReqCodeInvalidParams     = "01"
	ReqCodeInvalidPhone      = "02"
	ReqCodeInvalidSubID      = "03"
	ReqCodeInvalidSubmitTime = "04"
	ReqCodeContentParseError = "05"
	ReqCodeContentTooLong    = "06"
	ReqCodeExtendTooLong     = "07"
	ReqCodeIPAuthFailed      = "10"
	ReqCodeAuthFailed        = "11"
	ReqCodeBalanceQueryFail  = "12"
	ReqCodeBalanceQueryRate  = "19"
	ReqCodeInternalError     = "99"
)

var reqCodeMessages = map[string]string{
	ReqCodeSuccess:           "提交成功/查询成功",
	ReqCodeInvalidParams:     "提交参数异常：提交参数不完整，缺少必选参数",
	ReqCodeInvalidPhone:      "手机号参数异常",
	ReqCodeInvalidSubID:      "扩展号参数异常",
	ReqCodeInvalidSubmitTime: "提交时间参数异常",
	ReqCodeContentParseError: "短信内容解析异常",
	ReqCodeContentTooLong:    "提交内容超长",
	ReqCodeExtendTooLong:     "扩展参数超长：最大 64 位字符串",
	ReqCodeIPAuthFailed:      "IP 认证失败",
	ReqCodeAuthFailed:        "帐号密码认证失败",
	ReqCodeBalanceQueryFail:  "余额查询失败：后付费类型无需查询",
	ReqCodeBalanceQueryRate:  "余额查询超速：每分钟最多查询 1 次",
	ReqCodeInternalError:     "系统内部错误",
}

// ReqCodeMessage returns the documented description for a submission response
// code. Unknown codes return an empty string.
func ReqCodeMessage(code string) string {
	return reqCodeMessages[code]
}

// IsSubmitSuccess reports whether code indicates a successful submission.
func IsSubmitSuccess(code string) bool {
	return code == ReqCodeSuccess
}

// Delivery report state codes returned on the status report callback.
const (
	StateSuccess             = "0"
	StateInvalidPhone        = "GB:0002"
	StateSubIDTooLong        = "GB:0003"
	StateSubIDBlacklisted    = "GB:0004"
	StateUnsubscribed        = "GB:0013"
	StateForbiddenWord       = "GB:0014"
	StateInsufficientBalance = "GB:0015"
	StateDailyLimitReached   = "GB:0016"
	StateNoAvailableChannel  = "GB:0017"
	StateSubmitRateLimited   = "GB:0018"
	StateBalanceQueryLimited = "GB:0019"
	StateReportQueryLimited  = "GB:0020"
)

var stateMessages = map[string]string{
	StateSuccess:             "发送成功",
	StateInvalidPhone:        "手机号异常：手机号码不正确等",
	StateSubIDTooLong:        "扩展码超长",
	StateSubIDBlacklisted:    "账号扩展码黑名单",
	StateUnsubscribed:        "用户上行退订黑名单",
	StateForbiddenWord:       "短信内容中有违禁词",
	StateInsufficientBalance: "帐号余额不足",
	StateDailyLimitReached:   "帐号日发送上限",
	StateNoAvailableChannel:  "未找到可支持的通道：通道暂时无法发送此内容",
	StateSubmitRateLimited:   "短信提交超速：默认限制 100 次/秒",
	StateBalanceQueryLimited: "余额查询超速：默认限制 1 次/分钟",
	StateReportQueryLimited:  "状态报告主动查询超速：默认限制 1 次/秒",
}

// StateMessage returns the documented description for a delivery report state
// code. Unknown codes return an empty string.
func StateMessage(state string) string {
	return stateMessages[state]
}

// IsDelivered reports whether state indicates a successfully delivered message.
func IsDelivered(state string) bool {
	return state == StateSuccess
}
