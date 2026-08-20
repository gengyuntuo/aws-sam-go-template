package main

import (
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/gin-gonic/gin"

	"aws-sam-gin/internal/lambda/sqs"
	"aws-sam-gin/internal/logging"
)

func main() {
	logger, err := logging.New(gin.ReleaseMode)
	if err != nil {
		panic(err)
	}
	defer logging.Sync(logger)

	logger.Info("starting SQS lambda")

	handler := sqs.New(logger, nil)
	lambda.Start(handler.Handle)
}
