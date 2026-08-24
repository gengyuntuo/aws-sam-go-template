package main

import (
	"context"
	"fmt"

	"aws-sam-gin/internal/cloud"
	"aws-sam-gin/internal/config"
	"aws-sam-gin/internal/database"
	sqshandler "aws-sam-gin/internal/lambda/sqs"
	"aws-sam-gin/internal/logging"
	"aws-sam-gin/internal/repository"
	"aws-sam-gin/internal/sms/downlink"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/gin-gonic/gin"
)

func main() {
	logger, err := logging.New(gin.ReleaseMode)
	if err != nil {
		panic(err)
	}
	defer logging.Sync(logger)

	cfg, err := config.Load()
	if err != nil {
		panic(fmt.Errorf("load configuration: %w", err))
	}
	db, err := database.Open(cfg.Database)
	if err != nil {
		panic(err)
	}
	if db == nil {
		panic("DATABASE_DSN is required")
	}
	defer database.Close(db)

	awsClients, err := cloud.NewClients(context.Background(), cfg.AWS)
	if err != nil {
		panic(fmt.Errorf("load AWS configuration: %w", err))
	}
	store := downlink.NewDynamoStore(awsClients.DynamoDB, cfg.AWS.SmsRequestsTable)
	processor := downlink.NewProcessor(
		store,
		repository.NewSmsDelivery(db),
		downlink.YuexinFactory{BaseURL: cfg.SmsProvider.BaseURL},
	)

	logger.Info("starting SMS downlink SQS lambda")
	handler := sqshandler.New(logger, processor)
	lambda.Start(handler.Handle)
}
