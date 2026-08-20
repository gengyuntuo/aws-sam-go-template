package sqs

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"go.uber.org/zap"
)

func TestHandleReturnsEmptyBatchResponseOnSuccess(t *testing.T) {
	handler := New(zap.NewNop(), nil)

	resp, err := handler.Handle(context.Background(), events.SQSEvent{
		Records: []events.SQSMessage{
			{MessageId: "msg-1", Body: "hello"},
		},
	})
	if err != nil {
		t.Fatalf("handle: %v", err)
	}
	if len(resp.BatchItemFailures) != 0 {
		t.Fatalf("expected no batch failures, got %#v", resp.BatchItemFailures)
	}
}

func TestHandleReturnsBatchItemFailures(t *testing.T) {
	handler := New(zap.NewNop(), MessageProcessorFunc(func(context.Context, events.SQSMessage) error {
		return ErrInvalidMessage
	}))

	resp, err := handler.Handle(context.Background(), events.SQSEvent{
		Records: []events.SQSMessage{
			{MessageId: "msg-1", Body: "bad"},
		},
	})
	if err != nil {
		t.Fatalf("handle: %v", err)
	}
	if len(resp.BatchItemFailures) != 1 {
		t.Fatalf("expected 1 batch failure, got %#v", resp.BatchItemFailures)
	}
	if resp.BatchItemFailures[0].ItemIdentifier != "msg-1" {
		t.Fatalf("expected failure for msg-1, got %#v", resp.BatchItemFailures[0])
	}
}

func TestHandleProcessesMultipleMessages(t *testing.T) {
	var seen []string
	handler := New(zap.NewNop(), MessageProcessorFunc(func(_ context.Context, message events.SQSMessage) error {
		seen = append(seen, message.MessageId)
		if message.MessageId == "msg-2" {
			return errors.New("boom")
		}
		return nil
	}))

	resp, err := handler.Handle(context.Background(), events.SQSEvent{
		Records: []events.SQSMessage{
			{MessageId: "msg-1", Body: "one"},
			{MessageId: "msg-2", Body: "two"},
		},
	})
	if err != nil {
		t.Fatalf("handle: %v", err)
	}
	if len(seen) != 2 {
		t.Fatalf("expected both messages to be processed, got %#v", seen)
	}
	if len(resp.BatchItemFailures) != 1 || resp.BatchItemFailures[0].ItemIdentifier != "msg-2" {
		t.Fatalf("unexpected batch failures: %#v", resp.BatchItemFailures)
	}
}
