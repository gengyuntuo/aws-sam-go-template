package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"aws-sam-gin/internal/repository"
	"aws-sam-gin/internal/sms/downlink"
)

type fakeSmsDeliveryRepository struct {
	config repository.SmsDeliveryConfiguration
	err    error
}

func (f fakeSmsDeliveryRepository) GetDeliveryConfiguration(
	context.Context,
	string,
	string,
) (repository.SmsDeliveryConfiguration, error) {
	return f.config, f.err
}

func (fakeSmsDeliveryRepository) GetProviderAccount(
	context.Context,
	uint64,
) (repository.SmsProviderAccount, error) {
	return repository.SmsProviderAccount{}, errors.New("not implemented")
}

type fakeDownlinkStore struct {
	queued              downlink.Message
	enqueueFailedReqID  string
	enqueueFailedReason string
	putErr              error
	updateErr           error
}

func (f *fakeDownlinkStore) PutQueued(_ context.Context, message downlink.Message) error {
	f.queued = message
	return f.putErr
}

func (f *fakeDownlinkStore) MarkEnqueueFailed(
	_ context.Context,
	requestID string,
	errorMessage string,
	_ time.Time,
) error {
	f.enqueueFailedReqID = requestID
	f.enqueueFailedReason = errorMessage
	return f.updateErr
}

func (*fakeDownlinkStore) MarkProcessing(context.Context, string, time.Time) error {
	return errors.New("not implemented")
}

func (*fakeDownlinkStore) MarkSubmitted(
	context.Context,
	string,
	string,
	string,
	string,
	time.Time,
) error {
	return errors.New("not implemented")
}

func (*fakeDownlinkStore) MarkFailed(
	context.Context,
	string,
	string,
	string,
	string,
	time.Time,
) error {
	return errors.New("not implemented")
}

type fakeDownlinkQueue struct {
	message downlink.Message
	err     error
}

func (f *fakeDownlinkQueue) Send(_ context.Context, message downlink.Message) error {
	f.message = message
	return f.err
}

func newTestSmsSend(store *fakeDownlinkStore, queue *fakeDownlinkQueue) *smsSend {
	sender := NewSmsSend(
		fakeSmsDeliveryRepository{config: repository.SmsDeliveryConfiguration{
			AccountID:  7,
			SignID:     "sign-1",
			TemplateID: "provider-template-1",
		}},
		store,
		queue,
	).(*smsSend)
	sender.newID = func() (string, error) { return "base62-request-id", nil }
	sender.now = func() time.Time { return time.Date(2026, 8, 24, 10, 0, 0, 0, time.UTC) }
	sender.newCode = func() (string, error) { return "123456", nil }
	return sender
}

func TestSmsSendBatchPersistsAndQueuesSameRequest(t *testing.T) {
	store := &fakeDownlinkStore{}
	queue := &fakeDownlinkQueue{}
	sender := newTestSmsSend(store, queue)

	requestID, err := sender.SendBatch(context.Background(), SmsBatchSendInput{
		Metadata:   SmsRequestMetadata{APIKey: "api-key"},
		TemplateID: "template-1",
		Variables:  map[string]string{"name": "Alice"},
		Phones:     []string{"13400000000"},
	})
	if err != nil {
		t.Fatalf("send batch: %v", err)
	}
	if requestID != "base62-request-id" {
		t.Fatalf("unexpected request ID: %s", requestID)
	}
	if store.queued.RequestID != requestID || queue.message.RequestID != requestID {
		t.Fatalf("request ID was not propagated: store=%+v queue=%+v", store.queued, queue.message)
	}
	if queue.message.AccountID != 7 || queue.message.SignID != "sign-1" ||
		queue.message.TemplateID != "provider-template-1" {
		t.Fatalf("unexpected delivery configuration: %+v", queue.message)
	}
}

func TestSmsSendVerificationCodeOverridesCodeVariable(t *testing.T) {
	store := &fakeDownlinkStore{}
	queue := &fakeDownlinkQueue{}
	sender := newTestSmsSend(store, queue)

	_, err := sender.SendVerificationCode(context.Background(), SmsVerificationCodeSendInput{
		Metadata:   SmsRequestMetadata{APIKey: "api-key"},
		TemplateID: "template-1",
		Variables:  map[string]string{"code": "caller-value", "name": "Alice"},
		Phone:      "13400000000",
	})
	if err != nil {
		t.Fatalf("send verification code: %v", err)
	}
	if queue.message.Kind != downlink.KindVerification {
		t.Fatalf("unexpected kind: %s", queue.message.Kind)
	}
	if queue.message.Variables["code"] != "123456" {
		t.Fatalf("verification code was not replaced: %+v", queue.message.Variables)
	}
	if len(queue.message.Phones) != 1 || queue.message.Phones[0] != "13400000000" {
		t.Fatalf("unexpected phones: %+v", queue.message.Phones)
	}
}

func TestSmsSendMarksEnqueueFailure(t *testing.T) {
	store := &fakeDownlinkStore{}
	queue := &fakeDownlinkQueue{err: errors.New("SQS unavailable")}
	sender := newTestSmsSend(store, queue)

	_, err := sender.SendBatch(context.Background(), SmsBatchSendInput{
		Metadata:   SmsRequestMetadata{APIKey: "api-key"},
		TemplateID: "template-1",
		Variables:  map[string]string{"name": "Alice"},
		Phones:     []string{"13400000000"},
	})
	if !errors.Is(err, ErrSmsDeliveryUnavailable) {
		t.Fatalf("expected delivery unavailable, got %v", err)
	}
	if store.enqueueFailedReqID != "base62-request-id" ||
		store.enqueueFailedReason != "SQS unavailable" {
		t.Fatalf("enqueue failure was not persisted: %+v", store)
	}
}
