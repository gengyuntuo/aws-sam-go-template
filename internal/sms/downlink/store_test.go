package downlink

import (
	"context"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

type fakeDynamoDB struct {
	putInput    *dynamodb.PutItemInput
	updateInput *dynamodb.UpdateItemInput
}

func (f *fakeDynamoDB) PutItem(
	_ context.Context,
	input *dynamodb.PutItemInput,
	_ ...func(*dynamodb.Options),
) (*dynamodb.PutItemOutput, error) {
	f.putInput = input
	return &dynamodb.PutItemOutput{}, nil
}

func (f *fakeDynamoDB) UpdateItem(
	_ context.Context,
	input *dynamodb.UpdateItemInput,
	_ ...func(*dynamodb.Options),
) (*dynamodb.UpdateItemOutput, error) {
	f.updateInput = input
	return &dynamodb.UpdateItemOutput{}, nil
}

func TestDynamoStorePersistsQueuedRequest(t *testing.T) {
	client := &fakeDynamoDB{}
	store := NewDynamoStore(client, "sms_requests")
	message := Message{
		RequestID:  "request-1",
		AccountID:  7,
		Kind:       KindBatch,
		SignID:     "sign-1",
		TemplateID: "template-1",
		Variables:  map[string]string{"name": "Alice"},
		Phones:     []string{"13400000000"},
		CreatedAt:  time.Date(2026, 8, 24, 10, 0, 0, 0, time.UTC),
	}

	if err := store.PutQueued(context.Background(), message); err != nil {
		t.Fatalf("put queued: %v", err)
	}
	if client.putInput == nil || *client.putInput.TableName != "sms_requests" {
		t.Fatalf("unexpected put input: %+v", client.putInput)
	}
	requestID, ok := client.putInput.Item["reqId"].(*types.AttributeValueMemberS)
	if !ok || requestID.Value != "request-1" {
		t.Fatalf("unexpected request ID attribute: %#v", client.putInput.Item["reqId"])
	}
	status, ok := client.putInput.Item["status"].(*types.AttributeValueMemberS)
	if !ok || status.Value != string(StatusQueued) {
		t.Fatalf("unexpected status attribute: %#v", client.putInput.Item["status"])
	}
}

func TestDynamoStoreUpdatesProviderSubmission(t *testing.T) {
	client := &fakeDynamoDB{}
	store := NewDynamoStore(client, "sms_requests")

	if err := store.MarkSubmitted(
		context.Background(),
		"request-1",
		"provider-request-1",
		"00",
		"submitted",
		time.Date(2026, 8, 24, 10, 1, 0, 0, time.UTC),
	); err != nil {
		t.Fatalf("mark submitted: %v", err)
	}
	if client.updateInput == nil {
		t.Fatal("expected update input")
	}
	status, ok := client.updateInput.ExpressionAttributeValues[":status"].(*types.AttributeValueMemberS)
	if !ok || status.Value != string(StatusSubmitted) {
		t.Fatalf("unexpected status: %#v", client.updateInput.ExpressionAttributeValues[":status"])
	}
	providerRequestID, ok := client.updateInput.ExpressionAttributeValues[":providerRequestId"].(*types.AttributeValueMemberS)
	if !ok || providerRequestID.Value != "provider-request-1" {
		t.Fatalf("unexpected provider request ID: %#v", providerRequestID)
	}
	providerCode, ok := client.updateInput.ExpressionAttributeValues[":providerCode"].(*types.AttributeValueMemberS)
	if !ok || providerCode.Value != "00" {
		t.Fatalf("unexpected provider code: %#v", providerCode)
	}
	providerMessage, ok := client.updateInput.ExpressionAttributeValues[":providerMessage"].(*types.AttributeValueMemberS)
	if !ok || providerMessage.Value != "submitted" {
		t.Fatalf("unexpected provider message: %#v", providerMessage)
	}
}
