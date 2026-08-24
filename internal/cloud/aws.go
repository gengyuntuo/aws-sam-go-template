package cloud

import (
	"context"

	"aws-sam-gin/internal/config"

	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
)

type Clients struct {
	DynamoDB *dynamodb.Client
	SQS      *sqs.Client
}

func NewClients(ctx context.Context, cfg config.AWS) (Clients, error) {
	awsCfg, err := awsconfig.LoadDefaultConfig(ctx, awsconfig.WithRegion(cfg.Region))
	if err != nil {
		return Clients{}, err
	}

	dynamoClient := dynamodb.NewFromConfig(awsCfg, func(options *dynamodb.Options) {
		if cfg.DynamoDBEndpoint != "" {
			options.BaseEndpoint = &cfg.DynamoDBEndpoint
		}
	})
	sqsClient := sqs.NewFromConfig(awsCfg, func(options *sqs.Options) {
		if cfg.SQSEndpoint != "" {
			options.BaseEndpoint = &cfg.SQSEndpoint
		}
	})
	return Clients{DynamoDB: dynamoClient, SQS: sqsClient}, nil
}
