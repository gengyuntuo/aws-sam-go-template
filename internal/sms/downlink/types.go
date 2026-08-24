package downlink

import "time"

type Kind string

const (
	KindBatch        Kind = "batch"
	KindPersonalized Kind = "personalized"
	KindVerification Kind = "verification"
)

type PersonalizedMessage struct {
	Variables map[string]string `json:"variables" dynamodbav:"variables"`
	Phone     string            `json:"phone" dynamodbav:"phone"`
}

type Message struct {
	RequestID  string                `json:"reqId" dynamodbav:"reqId"`
	AccountID  uint64                `json:"accountId" dynamodbav:"accountId"`
	Kind       Kind                  `json:"kind" dynamodbav:"kind"`
	SignID     string                `json:"signId" dynamodbav:"signId"`
	TemplateID string                `json:"templateId" dynamodbav:"templateId"`
	Variables  map[string]string     `json:"variables,omitempty" dynamodbav:"variables,omitempty"`
	Phones     []string              `json:"phones,omitempty" dynamodbav:"phones,omitempty"`
	Messages   []PersonalizedMessage `json:"messages,omitempty" dynamodbav:"messages,omitempty"`
	CreatedAt  time.Time             `json:"createdAt" dynamodbav:"createdAt"`
}

type Status string

const (
	StatusQueued        Status = "queued"
	StatusEnqueueFailed Status = "enqueue_failed"
	StatusProcessing    Status = "processing"
	StatusSubmitted     Status = "submitted"
	StatusFailed        Status = "failed"
)

type Record struct {
	RequestID         string    `dynamodbav:"reqId"`
	Status            Status    `dynamodbav:"status"`
	Request           Message   `dynamodbav:"request"`
	ProviderRequestID string    `dynamodbav:"providerRequestId,omitempty"`
	ProviderCode      string    `dynamodbav:"providerCode,omitempty"`
	ProviderMessage   string    `dynamodbav:"providerMessage,omitempty"`
	ErrorMessage      string    `dynamodbav:"errorMessage,omitempty"`
	CreatedAt         time.Time `dynamodbav:"createdAt"`
	UpdatedAt         time.Time `dynamodbav:"updatedAt"`
}
