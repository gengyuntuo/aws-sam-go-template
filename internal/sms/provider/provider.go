package provider

import "context"

type Provider interface {
	SendBatch(context.Context, BatchRequest) (Submission, error)
	SendPointToPoint(context.Context, PointToPointRequest) (Submission, error)
}

type BatchRequest struct {
	SignID     string
	TemplateID string
	Variables  map[string]string
	Phones     []string
	SubID      string
	Extend     string
}

type PointToPointMessage struct {
	Variables map[string]string
	Phones    []string
}

type PointToPointRequest struct {
	SignID     string
	TemplateID string
	Messages   []PointToPointMessage
	SubID      string
	Extend     string
}

type Submission struct {
	RequestID string
	Code      string
	Message   string
}
