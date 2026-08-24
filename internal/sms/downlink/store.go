package downlink

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

type DynamoDBAPI interface {
	PutItem(context.Context, *dynamodb.PutItemInput, ...func(*dynamodb.Options)) (*dynamodb.PutItemOutput, error)
	UpdateItem(context.Context, *dynamodb.UpdateItemInput, ...func(*dynamodb.Options)) (*dynamodb.UpdateItemOutput, error)
}

type Store interface {
	PutQueued(ctx context.Context, message Message) error
	MarkEnqueueFailed(ctx context.Context, requestID string, errorMessage string, updatedAt time.Time) error
	MarkProcessing(ctx context.Context, requestID string, updatedAt time.Time) error
	MarkSubmitted(
		ctx context.Context,
		requestID string,
		providerRequestID string,
		providerCode string,
		providerMessage string,
		updatedAt time.Time,
	) error
	MarkFailed(
		ctx context.Context,
		requestID string,
		providerCode string,
		providerMessage string,
		errorMessage string,
		updatedAt time.Time,
	) error
}

type DynamoStore struct {
	client    DynamoDBAPI
	tableName string
}

func NewDynamoStore(client DynamoDBAPI, tableName string) *DynamoStore {
	return &DynamoStore{client: client, tableName: tableName}
}

func (s *DynamoStore) PutQueued(ctx context.Context, message Message) error {
	if s == nil || s.client == nil || s.tableName == "" {
		return fmt.Errorf("DynamoDB SMS request store is not configured")
	}
	record := Record{
		RequestID: message.RequestID,
		Status:    StatusQueued,
		Request:   message,
		CreatedAt: message.CreatedAt,
		UpdatedAt: message.CreatedAt,
	}
	item, err := attributevalue.MarshalMap(record)
	if err != nil {
		return fmt.Errorf("marshal SMS request: %w", err)
	}
	_, err = s.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:           aws.String(s.tableName),
		Item:                item,
		ConditionExpression: aws.String("attribute_not_exists(reqId)"),
	})
	if err != nil {
		return fmt.Errorf("put SMS request: %w", err)
	}
	return nil
}

func (s *DynamoStore) MarkEnqueueFailed(
	ctx context.Context,
	requestID string,
	errorMessage string,
	updatedAt time.Time,
) error {
	return s.updateStatus(ctx, requestID, StatusEnqueueFailed, map[string]types.AttributeValue{
		":errorMessage": &types.AttributeValueMemberS{Value: errorMessage},
	}, "errorMessage = :errorMessage", updatedAt)
}

func (s *DynamoStore) MarkProcessing(ctx context.Context, requestID string, updatedAt time.Time) error {
	return s.updateStatus(ctx, requestID, StatusProcessing, nil, "", updatedAt)
}

func (s *DynamoStore) MarkSubmitted(
	ctx context.Context,
	requestID string,
	providerRequestID string,
	providerCode string,
	providerMessage string,
	updatedAt time.Time,
) error {
	return s.updateStatus(ctx, requestID, StatusSubmitted, map[string]types.AttributeValue{
		":providerRequestId": &types.AttributeValueMemberS{Value: providerRequestID},
		":providerCode":      &types.AttributeValueMemberS{Value: providerCode},
		":providerMessage":   &types.AttributeValueMemberS{Value: providerMessage},
	}, "providerRequestId = :providerRequestId, providerCode = :providerCode, providerMessage = :providerMessage", updatedAt)
}

func (s *DynamoStore) MarkFailed(
	ctx context.Context,
	requestID string,
	providerCode string,
	providerMessage string,
	errorMessage string,
	updatedAt time.Time,
) error {
	extraValues := map[string]types.AttributeValue{
		":providerCode":    &types.AttributeValueMemberS{Value: providerCode},
		":providerMessage": &types.AttributeValueMemberS{Value: providerMessage},
		":errorMessage":    &types.AttributeValueMemberS{Value: errorMessage},
	}
	return s.updateStatus(
		ctx,
		requestID,
		StatusFailed,
		extraValues,
		"providerCode = :providerCode, providerMessage = :providerMessage, errorMessage = :errorMessage",
		updatedAt,
	)
}

func (s *DynamoStore) updateStatus(
	ctx context.Context,
	requestID string,
	status Status,
	extraValues map[string]types.AttributeValue,
	extraExpression string,
	updatedAt time.Time,
) error {
	if s == nil || s.client == nil || s.tableName == "" {
		return fmt.Errorf("DynamoDB SMS request store is not configured")
	}
	values := map[string]types.AttributeValue{
		":status":    &types.AttributeValueMemberS{Value: string(status)},
		":updatedAt": &types.AttributeValueMemberS{Value: updatedAt.Format(time.RFC3339Nano)},
	}
	for key, value := range extraValues {
		values[key] = value
	}
	updateExpression := "SET #status = :status, updatedAt = :updatedAt"
	if extraExpression != "" {
		updateExpression += ", " + extraExpression
	}
	_, err := s.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName: aws.String(s.tableName),
		Key: map[string]types.AttributeValue{
			"reqId": &types.AttributeValueMemberS{Value: requestID},
		},
		ExpressionAttributeNames: map[string]string{
			"#status": "status",
		},
		ExpressionAttributeValues: values,
		UpdateExpression:          aws.String(updateExpression),
		ConditionExpression:       aws.String("attribute_exists(reqId)"),
	})
	if err != nil {
		return fmt.Errorf("update SMS request status: %w", err)
	}
	return nil
}
