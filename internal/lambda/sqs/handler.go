package sqs

import (
	"context"
	"errors"

	"github.com/aws/aws-lambda-go/events"
	"go.uber.org/zap"
)

type MessageProcessor interface {
	ProcessMessage(ctx context.Context, message events.SQSMessage) error
}

type MessageProcessorFunc func(ctx context.Context, message events.SQSMessage) error

func (f MessageProcessorFunc) ProcessMessage(ctx context.Context, message events.SQSMessage) error {
	return f(ctx, message)
}

type Handler struct {
	logger    *zap.Logger
	processor MessageProcessor
}

func New(logger *zap.Logger, processor MessageProcessor) *Handler {
	if logger == nil {
		logger = zap.NewNop()
	}
	if processor == nil {
		processor = MessageProcessorFunc(func(ctx context.Context, message events.SQSMessage) error {
			logger.Info("processed SQS message",
				zap.String("messageID", message.MessageId),
				zap.String("body", message.Body),
				zap.Int("attributes", len(message.Attributes)),
				zap.Int("messageAttributes", len(message.MessageAttributes)),
			)
			_ = ctx
			return nil
		})
	}

	return &Handler{
		logger:    logger,
		processor: processor,
	}
}

func (h *Handler) Handle(ctx context.Context, event events.SQSEvent) (events.SQSEventResponse, error) {
	failures := make([]events.SQSBatchItemFailure, 0)

	for _, record := range event.Records {
		if err := h.processor.ProcessMessage(ctx, record); err != nil {
			h.logger.Error("failed to process SQS message",
				zap.String("messageID", record.MessageId),
				zap.Error(err),
			)
			failures = append(failures, events.SQSBatchItemFailure{
				ItemIdentifier: record.MessageId,
			})
		}
	}

	if len(failures) == 0 {
		return events.SQSEventResponse{}, nil
	}

	return events.SQSEventResponse{BatchItemFailures: failures}, nil
}

var ErrInvalidMessage = errors.New("invalid SQS message")
