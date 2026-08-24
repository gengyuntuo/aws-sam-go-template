package downlink

import (
	"context"
	"errors"
	"testing"
	"time"

	"aws-sam-gin/internal/repository"
	"aws-sam-gin/internal/sms/provider"

	"github.com/aws/aws-lambda-go/events"
)

type processorStore struct {
	status            Status
	providerRequestID string
	providerCode      string
	providerMessage   string
	errorMessage      string
}

func (*processorStore) PutQueued(context.Context, Message) error {
	return errors.New("not implemented")
}

func (*processorStore) MarkEnqueueFailed(context.Context, string, string, time.Time) error {
	return errors.New("not implemented")
}

func (s *processorStore) MarkProcessing(context.Context, string, time.Time) error {
	s.status = StatusProcessing
	return nil
}

func (s *processorStore) MarkSubmitted(
	_ context.Context,
	_ string,
	providerRequestID string,
	providerCode string,
	providerMessage string,
	_ time.Time,
) error {
	s.status = StatusSubmitted
	s.providerRequestID = providerRequestID
	s.providerCode = providerCode
	s.providerMessage = providerMessage
	return nil
}

func (s *processorStore) MarkFailed(
	_ context.Context,
	_ string,
	providerCode string,
	providerMessage string,
	errorMessage string,
	_ time.Time,
) error {
	s.status = StatusFailed
	s.providerCode = providerCode
	s.providerMessage = providerMessage
	s.errorMessage = errorMessage
	return nil
}

type processorDeliveryRepository struct {
	account repository.SmsProviderAccount
	err     error
}

func (processorDeliveryRepository) GetDeliveryConfiguration(
	context.Context,
	string,
	string,
) (repository.SmsDeliveryConfiguration, error) {
	return repository.SmsDeliveryConfiguration{}, errors.New("not implemented")
}

func (r processorDeliveryRepository) GetProviderAccount(
	context.Context,
	uint64,
) (repository.SmsProviderAccount, error) {
	return r.account, r.err
}

type fakeProvider struct {
	batchRequest provider.BatchRequest
	p2pRequest   provider.PointToPointRequest
	submission   provider.Submission
	err          error
}

func (p *fakeProvider) SendBatch(
	_ context.Context,
	request provider.BatchRequest,
) (provider.Submission, error) {
	p.batchRequest = request
	return p.submission, p.err
}

func (p *fakeProvider) SendPointToPoint(
	_ context.Context,
	request provider.PointToPointRequest,
) (provider.Submission, error) {
	p.p2pRequest = request
	return p.submission, p.err
}

type fakeProviderFactory struct {
	provider provider.Provider
	err      error
}

func (f fakeProviderFactory) New(repository.SmsProviderAccount) (provider.Provider, error) {
	return f.provider, f.err
}

func TestProcessorSendsBatchAndMarksSubmitted(t *testing.T) {
	store := &processorStore{}
	smsProvider := &fakeProvider{
		submission: provider.Submission{
			RequestID: "provider-request-id",
			Code:      "00",
			Message:   "submitted",
		},
	}
	processor := NewProcessor(
		store,
		processorDeliveryRepository{account: repository.SmsProviderAccount{
			Name:     "provider-account",
			Password: "provider-password",
		}},
		fakeProviderFactory{provider: smsProvider},
	)

	err := processor.ProcessMessage(context.Background(), events.SQSMessage{
		Body: `{"reqId":"request-1","accountId":7,"kind":"batch","signId":"sign-1","templateId":"template-1","variables":{"name":"Alice"},"phones":["13400000000"],"createdAt":"2026-08-24T10:00:00Z"}`,
	})
	if err != nil {
		t.Fatalf("process message: %v", err)
	}
	if smsProvider.batchRequest.SignID != "sign-1" ||
		smsProvider.batchRequest.TemplateID != "template-1" ||
		smsProvider.batchRequest.Variables["name"] != "Alice" {
		t.Fatalf("unexpected provider request: %+v", smsProvider.batchRequest)
	}
	if store.status != StatusSubmitted ||
		store.providerRequestID != "provider-request-id" ||
		store.providerCode != "00" ||
		store.providerMessage != "submitted" {
		t.Fatalf("unexpected store state: %+v", store)
	}
}

func TestProcessorRecordsTerminalVendorErrorWithoutRetry(t *testing.T) {
	store := &processorStore{}
	smsProvider := &fakeProvider{err: provider.VendorError{
		Code:      "12",
		Message:   "invalid template",
		RequestID: "provider-request-id",
	}}
	processor := NewProcessor(
		store,
		processorDeliveryRepository{account: repository.SmsProviderAccount{Name: "name", Password: "password"}},
		fakeProviderFactory{provider: smsProvider},
	)

	err := processor.ProcessMessage(context.Background(), events.SQSMessage{
		Body: `{"reqId":"request-1","accountId":7,"kind":"batch","signId":"sign-1","templateId":"template-1","variables":{"name":"Alice"},"phones":["13400000000"],"createdAt":"2026-08-24T10:00:00Z"}`,
	})
	if err != nil {
		t.Fatalf("terminal vendor error should not retry: %v", err)
	}
	if store.status != StatusFailed || store.providerCode != "12" ||
		store.providerMessage != "invalid template" {
		t.Fatalf("unexpected store state: %+v", store)
	}
}

func TestProcessorReturnsTransientProviderErrorForRetry(t *testing.T) {
	store := &processorStore{}
	smsProvider := &fakeProvider{err: errors.New("network unavailable")}
	processor := NewProcessor(
		store,
		processorDeliveryRepository{account: repository.SmsProviderAccount{Name: "name", Password: "password"}},
		fakeProviderFactory{provider: smsProvider},
	)

	err := processor.ProcessMessage(context.Background(), events.SQSMessage{
		Body: `{"reqId":"request-1","accountId":7,"kind":"batch","signId":"sign-1","templateId":"template-1","variables":{"name":"Alice"},"phones":["13400000000"],"createdAt":"2026-08-24T10:00:00Z"}`,
	})
	if err == nil {
		t.Fatal("expected transient error")
	}
	if store.status != StatusFailed || store.errorMessage != "network unavailable" {
		t.Fatalf("unexpected store state: %+v", store)
	}
}
