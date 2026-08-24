package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"aws-sam-gin/internal/dto"
	"aws-sam-gin/internal/service"

	"github.com/gin-gonic/gin"
)

type fakeSmsCallbackService struct {
	uplink func(service.SmsUplinkMessage) error
	report func(service.SmsDeliveryReport) error
}

func (f fakeSmsCallbackService) HandleUplink(_ context.Context, message service.SmsUplinkMessage) error {
	if f.uplink == nil {
		return errors.New("not implemented")
	}
	return f.uplink(message)
}

func (f fakeSmsCallbackService) HandleDeliveryReport(_ context.Context, report service.SmsDeliveryReport) error {
	if f.report == nil {
		return errors.New("not implemented")
	}
	return f.report(report)
}

func newSmsCallbackEngine(svc service.SmsCallbackService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	h := NewSmsCallback(svc)
	engine.GET("/sms/callback", h.Receive)
	engine.POST("/sms/callback", h.Receive)
	engine.GET("/sms/callback/uplink", h.Uplink)
	engine.GET("/sms/callback/report", h.DeliveryReport)
	return engine
}

func TestSmsCallbackDispatchesUplink(t *testing.T) {
	var got service.SmsUplinkMessage
	engine := newSmsCallbackEngine(fakeSmsCallbackService{
		uplink: func(message service.SmsUplinkMessage) error {
			got = message
			return nil
		},
	})

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/sms/callback?msgtype=0&phone=13400000000&subid=1234&content=%E7%94%A8%E6%88%B7%E5%9B%9E%E5%A4%8D%E5%86%85%E5%AE%B9&receivetime=20160101081220", nil)
	engine.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, recorder.Code, recorder.Body.String())
	}
	if got.Phone != "13400000000" || got.SubID != "1234" || got.Content != "用户回复内容" {
		t.Fatalf("unexpected uplink message: %+v", got)
	}
	if got.ReceiveTime.Format(service.SmsCallbackTimeLayout) != "20160101081220" {
		t.Fatalf("unexpected receive time: %s", got.ReceiveTime)
	}

	var response dto.Response[dto.SmsCallbackResponse]
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if response.Code != 0 || response.Data.MsgType != "0" || response.Data.Phone != "13400000000" {
		t.Fatalf("unexpected response: %s", recorder.Body.String())
	}
}

func TestSmsCallbackAcceptsFormPost(t *testing.T) {
	var got service.SmsUplinkMessage
	engine := newSmsCallbackEngine(fakeSmsCallbackService{
		uplink: func(message service.SmsUplinkMessage) error {
			got = message
			return nil
		},
	})

	recorder := httptest.NewRecorder()
	body := "msgtype=0&phone=13400000000&content=hello&receivetime=20160101081220"
	request := httptest.NewRequest(http.MethodPost, "/sms/callback", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	engine.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, recorder.Code, recorder.Body.String())
	}
	if got.Content != "hello" {
		t.Fatalf("unexpected uplink content: %+v", got)
	}
}

func TestSmsCallbackDispatchesDeliveryReport(t *testing.T) {
	var got service.SmsDeliveryReport
	engine := newSmsCallbackEngine(fakeSmsCallbackService{
		report: func(report service.SmsDeliveryReport) error {
			got = report
			return nil
		},
	})

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/sms/callback?msgtype=2&phone=13400000000&reqid=16011514475100000001&receivetime=20160101081220&sendtime=20160101081218&state=0", nil)
	engine.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, recorder.Code, recorder.Body.String())
	}
	if got.RequestID != "16011514475100000001" || got.State != "0" || !got.Delivered {
		t.Fatalf("unexpected delivery report: %+v", got)
	}
	if got.StateMessage != "发送成功" {
		t.Fatalf("unexpected state message: %s", got.StateMessage)
	}
	if got.SendTime.Format(service.SmsCallbackTimeLayout) != "20160101081218" {
		t.Fatalf("unexpected send time: %s", got.SendTime)
	}
}

func TestSmsCallbackDeliveryReportMapsFailureState(t *testing.T) {
	var got service.SmsDeliveryReport
	engine := newSmsCallbackEngine(fakeSmsCallbackService{
		report: func(report service.SmsDeliveryReport) error {
			got = report
			return nil
		},
	})

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/sms/callback/report?msgtype=2&phone=13400000000&reqid=REQ1&receivetime=20160101081220&sendtime=20160101081218&state=GB:0015", nil)
	engine.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, recorder.Code, recorder.Body.String())
	}
	if got.Delivered {
		t.Fatalf("expected delivered=false for state %s", got.State)
	}
	if got.StateMessage != "帐号余额不足" {
		t.Fatalf("unexpected state message: %s", got.StateMessage)
	}

	var response dto.Response[dto.SmsCallbackResponse]
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if response.Data.Delivered == nil || *response.Data.Delivered {
		t.Fatalf("unexpected delivered flag: %s", recorder.Body.String())
	}
}

func TestSmsCallbackRejectsUnsupportedMsgType(t *testing.T) {
	engine := newSmsCallbackEngine(fakeSmsCallbackService{})

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/sms/callback?msgtype=9&phone=13400000000", nil)
	engine.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, recorder.Code)
	}
	if recorder.Body.String() != `{"code":1,"msg":"unsupported msgtype"}` {
		t.Fatalf("unexpected body: %s", recorder.Body.String())
	}
}

func TestSmsCallbackRejectsMissingParameters(t *testing.T) {
	engine := newSmsCallbackEngine(fakeSmsCallbackService{})

	cases := []struct {
		name string
		url  string
	}{
		{name: "missing msgtype", url: "/sms/callback?phone=13400000000"},
		{name: "uplink missing content", url: "/sms/callback?msgtype=0&phone=13400000000&receivetime=20160101081220"},
		{name: "report missing reqid", url: "/sms/callback?msgtype=2&phone=13400000000&receivetime=20160101081220&sendtime=20160101081218&state=0"},
		{name: "uplink wrong msgtype for route", url: "/sms/callback/uplink?msgtype=2&phone=13400000000&content=x&receivetime=20160101081220"},
		{name: "invalid receivetime length", url: "/sms/callback?msgtype=0&phone=13400000000&content=x&receivetime=2016010108"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			engine.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, tc.url, nil))
			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("expected status %d, got %d: %s", http.StatusBadRequest, recorder.Code, recorder.Body.String())
			}
		})
	}
}

func TestSmsCallbackRejectsInvalidTimestampValue(t *testing.T) {
	engine := newSmsCallbackEngine(fakeSmsCallbackService{})

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/sms/callback?msgtype=0&phone=13400000000&content=x&receivetime=20161332081220", nil)
	engine.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, recorder.Code)
	}
	if recorder.Body.String() != `{"code":1,"msg":"invalid receivetime"}` {
		t.Fatalf("unexpected body: %s", recorder.Body.String())
	}
}

func TestSmsCallbackReturnsInternalErrorOnServiceFailure(t *testing.T) {
	engine := newSmsCallbackEngine(fakeSmsCallbackService{
		uplink: func(service.SmsUplinkMessage) error { return errors.New("boom") },
	})

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/sms/callback?msgtype=0&phone=13400000000&content=x&receivetime=20160101081220", nil)
	engine.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, recorder.Code)
	}
}
