package main

import (
	"context"
	"os"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"aws-sam-gin/internal/lambda/sqs"
	"aws-sam-gin/internal/logging"
)

// Lambda entrypoint that consumes both SMS dead-letter queues.
func main() {
	logger, err := logging.New(gin.ReleaseMode)
	if err != nil {
		panic(err)
	}
	defer logging.Sync(logger)

	firehoseStream := os.Getenv("FIREHOSE_STREAM_NAME")

	logger.Info("starting DLQ SQS lambda",
		zap.String("firehoseStream", firehoseStream),
	)

	processor := sqs.MessageProcessorFunc(func(ctx context.Context, message events.SQSMessage) error {
		// TODO: implement dead-letter message archiving (e.g. forward to Firehose).
		logger.Info("received dead-letter message",
			zap.String("messageID", message.MessageId),
			zap.String("sourceQueue", message.EventSourceARN),
		)
		return nil
	})

	handler := sqs.New(logger, processor)
	lambda.Start(handler.Handle)
}
