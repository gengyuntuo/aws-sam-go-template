package yuexin

import "testing"

func TestReqCodeMessage(t *testing.T) {
	cases := map[string]string{
		ReqCodeSuccess:          "提交成功/查询成功",
		ReqCodeInvalidPhone:     "手机号参数异常",
		ReqCodeExtendTooLong:    "扩展参数超长：最大 64 位字符串",
		ReqCodeAuthFailed:       "帐号密码认证失败",
		ReqCodeBalanceQueryRate: "余额查询超速：每分钟最多查询 1 次",
		ReqCodeInternalError:    "系统内部错误",
	}
	for code, want := range cases {
		if got := ReqCodeMessage(code); got != want {
			t.Errorf("ReqCodeMessage(%s): got %q, want %q", code, got, want)
		}
	}
	if got := ReqCodeMessage("ZZ"); got != "" {
		t.Errorf("ReqCodeMessage(unknown): got %q, want empty", got)
	}
}

func TestIsSubmitSuccess(t *testing.T) {
	if !IsSubmitSuccess(ReqCodeSuccess) {
		t.Error("IsSubmitSuccess(00): got false, want true")
	}
	if IsSubmitSuccess(ReqCodeInvalidParams) {
		t.Error("IsSubmitSuccess(01): got true, want false")
	}
}

func TestStateMessage(t *testing.T) {
	cases := map[string]string{
		StateSuccess:             "发送成功",
		StateInvalidPhone:        "手机号异常：手机号码不正确等",
		StateUnsubscribed:        "用户上行退订黑名单",
		StateInsufficientBalance: "帐号余额不足",
		StateNoAvailableChannel:  "未找到可支持的通道：通道暂时无法发送此内容",
		StateReportQueryLimited:  "状态报告主动查询超速：默认限制 1 次/秒",
	}
	for state, want := range cases {
		if got := StateMessage(state); got != want {
			t.Errorf("StateMessage(%s): got %q, want %q", state, got, want)
		}
	}
	if got := StateMessage("GB:9999"); got != "" {
		t.Errorf("StateMessage(unknown): got %q, want empty", got)
	}
}

func TestIsDelivered(t *testing.T) {
	if !IsDelivered(StateSuccess) {
		t.Error("IsDelivered(0): got false, want true")
	}
	if IsDelivered(StateInvalidPhone) {
		t.Error("IsDelivered(GB:0002): got true, want false")
	}
}

func TestVendorErrorFallsBackToCodeMessage(t *testing.T) {
	err := vendorError(response{Code: ReqCodeAuthFailed, RequestID: "req-1"})
	if err.Message != "帐号密码认证失败" {
		t.Errorf("Message: got %q, want 帐号密码认证失败", err.Message)
	}

	err = vendorError(response{Code: ReqCodeAuthFailed, Message: "vendor text", RequestID: "req-1"})
	if err.Message != "vendor text" {
		t.Errorf("Message: got %q, want vendor text", err.Message)
	}
}
