package service

import (
	"context"
	"time"

	"go.uber.org/zap"
)

// SmsCallbackTimeLayout is the timestamp layout used by the SMS platform callbacks.
const SmsCallbackTimeLayout = "20060102150405"

// SmsUplinkMessage is an uplink (MO) message reported by the SMS platform.
type SmsUplinkMessage struct {
	Phone       string
	SubID       string
	Content     string
	ReceiveTime time.Time
}

// SmsDeliveryReport is a delivery status report pushed by the SMS platform.
// RequestID together with Phone matches the report back to a submission.
type SmsDeliveryReport struct {
	Phone        string
	RequestID    string
	ReceiveTime  time.Time
	SendTime     time.Time
	State        string
	StateMessage string
	Delivered    bool
}

// SmsCallbackService consumes callbacks pushed by the SMS platform.
type SmsCallbackService interface {
	HandleUplink(ctx context.Context, message SmsUplinkMessage) error
	HandleDeliveryReport(ctx context.Context, report SmsDeliveryReport) error
}

type loggingSmsCallback struct {
	logger *zap.Logger
}

// NewSmsCallback returns a SmsCallbackService that records callbacks via logger.
// It is the default sink until downstream persistence or queueing is wired in.
func NewSmsCallback(logger *zap.Logger) SmsCallbackService {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &loggingSmsCallback{logger: logger}
}

func (s *loggingSmsCallback) HandleUplink(_ context.Context, message SmsUplinkMessage) error {
	s.logger.Info("received SMS uplink callback",
		zap.String("phone", message.Phone),
		zap.String("subId", message.SubID),
		zap.String("content", message.Content),
		zap.Time("receiveTime", message.ReceiveTime),
	)
	return nil
}

func (s *loggingSmsCallback) HandleDeliveryReport(_ context.Context, report SmsDeliveryReport) error {
	s.logger.Info("received SMS delivery report callback",
		zap.String("phone", report.Phone),
		zap.String("requestId", report.RequestID),
		zap.String("state", report.State),
		zap.String("stateMessage", report.StateMessage),
		zap.Bool("delivered", report.Delivered),
		zap.Time("sendTime", report.SendTime),
		zap.Time("receiveTime", report.ReceiveTime),
	)
	return nil
}
