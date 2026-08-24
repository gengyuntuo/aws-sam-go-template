package downlink

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/sqs"
)

type fakeSQS struct {
	input *sqs.SendMessageInput
}

func (f *fakeSQS) SendMessage(
	_ context.Context,
	input *sqs.SendMessageInput,
	_ ...func(*sqs.Options),
) (*sqs.SendMessageOutput, error) {
	f.input = input
	return &sqs.SendMessageOutput{}, nil
}

func TestSQSQueueSerializesDownlinkMessage(t *testing.T) {
	client := &fakeSQS{}
	queue := NewSQSQueue(client, "https://sqs.example/queue")
	message := Message{
		RequestID:  "request-1",
		AccountID:  7,
		Kind:       KindPersonalized,
		SignID:     "sign-1",
		TemplateID: "template-1",
		Messages: []PersonalizedMessage{
			{Phone: "13400000000", Variables: map[string]string{"name": "Alice"}},
		},
	}

	if err := queue.Send(context.Background(), message); err != nil {
		t.Fatalf("send: %v", err)
	}
	if client.input == nil || *client.input.QueueUrl != "https://sqs.example/queue" {
		t.Fatalf("unexpected SQS input: %+v", client.input)
	}
	var got Message
	if err := json.Unmarshal([]byte(*client.input.MessageBody), &got); err != nil {
		t.Fatalf("decode message body: %v", err)
	}
	if got.RequestID != message.RequestID || got.Messages[0].Phone != "13400000000" {
		t.Fatalf("unexpected message body: %+v", got)
	}
}
