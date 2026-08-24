package main

import (
	"context"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"aws-sam-gin/internal/lambda/sqs"
	"aws-sam-gin/internal/logging"
)

// Lambda entrypoint for the SMS uplink (MO) queue.
func main() {
	logger, err := logging.New(gin.ReleaseMode)
	if err != nil {
		panic(err)
	}
	defer logging.Sync(logger)

	logger.Info("starting SMS uplink SQS lambda")

	processor := sqs.MessageProcessorFunc(func(ctx context.Context, message events.SQSMessage) error {
		// TODO: implement SMS uplink message processing.
		logger.Info("received SMS uplink message",
			zap.String("messageID", message.MessageId),
		)
		return nil
	})

	handler := sqs.New(logger, processor)
	lambda.Start(handler.Handle)
}
