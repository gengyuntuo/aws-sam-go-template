package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"time"

	"aws-sam-gin/internal/repository"
	"aws-sam-gin/internal/sms/downlink"
	"aws-sam-gin/internal/util"
)

var ErrSmsDeliveryUnavailable = errors.New("SMS delivery infrastructure unavailable")

type SmsRequestMetadata struct {
	APIKey    string
	Timestamp string
	Nonce     string
	Signature string
}

type SmsBatchSendInput struct {
	Metadata   SmsRequestMetadata
	TemplateID string
	Variables  map[string]string
	Phones     []string
}

type SmsPersonalizedMessage struct {
	Variables map[string]string
	Phone     string
}

type SmsPersonalizedSendInput struct {
	Metadata   SmsRequestMetadata
	TemplateID string
	Messages   []SmsPersonalizedMessage
}

type SmsVerificationCodeSendInput struct {
	Metadata   SmsRequestMetadata
	TemplateID string
	Variables  map[string]string
	Phone      string
}

type SmsVerificationCodeVerifyInput struct {
	Metadata   SmsRequestMetadata
	TemplateID string
	Code       string
	Phone      string
}

type SmsSendService interface {
	SendBatch(ctx context.Context, input SmsBatchSendInput) (string, error)
	SendPersonalized(ctx context.Context, input SmsPersonalizedSendInput) (string, error)
	SendVerificationCode(ctx context.Context, input SmsVerificationCodeSendInput) (string, error)
	VerifyCode(ctx context.Context, input SmsVerificationCodeVerifyInput) (string, error)
}

type smsSend struct {
	deliveries repository.SmsDeliveryRepository
	store      downlink.Store
	queue      downlink.Queue
	newID      func() (string, error)
	now        func() time.Time
	newCode    func() (string, error)
}

func NewSmsSend(
	deliveries repository.SmsDeliveryRepository,
	store downlink.Store,
	queue downlink.Queue,
) SmsSendService {
	return &smsSend{
		deliveries: deliveries,
		store:      store,
		queue:      queue,
		newID:      util.NewUUIDBase62,
		now:        time.Now,
		newCode:    newVerificationCode,
	}
}

func (s *smsSend) SendBatch(ctx context.Context, input SmsBatchSendInput) (string, error) {
	config, err := s.deliveryConfiguration(ctx, input.Metadata.APIKey, input.TemplateID)
	if err != nil {
		return "", err
	}
	return s.publish(ctx, downlink.Message{
		AccountID:  config.AccountID,
		Kind:       downlink.KindBatch,
		SignID:     config.SignID,
		TemplateID: config.TemplateID,
		Variables:  cloneVariables(input.Variables),
		Phones:     append([]string(nil), input.Phones...),
	})
}

func (s *smsSend) SendPersonalized(
	ctx context.Context,
	input SmsPersonalizedSendInput,
) (string, error) {
	config, err := s.deliveryConfiguration(ctx, input.Metadata.APIKey, input.TemplateID)
	if err != nil {
		return "", err
	}
	messages := make([]downlink.PersonalizedMessage, len(input.Messages))
	for i, message := range input.Messages {
		messages[i] = downlink.PersonalizedMessage{
			Variables: cloneVariables(message.Variables),
			Phone:     message.Phone,
		}
	}
	return s.publish(ctx, downlink.Message{
		AccountID:  config.AccountID,
		Kind:       downlink.KindPersonalized,
		SignID:     config.SignID,
		TemplateID: config.TemplateID,
		Messages:   messages,
	})
}

func (s *smsSend) SendVerificationCode(
	ctx context.Context,
	input SmsVerificationCodeSendInput,
) (string, error) {
	config, err := s.deliveryConfiguration(ctx, input.Metadata.APIKey, input.TemplateID)
	if err != nil {
		return "", err
	}
	code, err := s.newCode()
	if err != nil {
		return "", fmt.Errorf("generate verification code: %w", err)
	}
	variables := cloneVariables(input.Variables)
	variables["code"] = code
	return s.publish(ctx, downlink.Message{
		AccountID:  config.AccountID,
		Kind:       downlink.KindVerification,
		SignID:     config.SignID,
		TemplateID: config.TemplateID,
		Variables:  variables,
		Phones:     []string{input.Phone},
	})
}

func (*smsSend) VerifyCode(context.Context, SmsVerificationCodeVerifyInput) (string, error) {
	return "", nil
}

func (s *smsSend) deliveryConfiguration(
	ctx context.Context,
	apiKey string,
	templateID string,
) (repository.SmsDeliveryConfiguration, error) {
	if s == nil || s.deliveries == nil {
		return repository.SmsDeliveryConfiguration{}, ErrSmsDeliveryUnavailable
	}
	return s.deliveries.GetDeliveryConfiguration(ctx, apiKey, templateID)
}

func (s *smsSend) publish(ctx context.Context, message downlink.Message) (string, error) {
	if s.store == nil || s.queue == nil {
		return "", ErrSmsDeliveryUnavailable
	}
	requestID, err := s.newID()
	if err != nil {
		return "", fmt.Errorf("generate SMS request ID: %w", err)
	}
	message.RequestID = requestID
	message.CreatedAt = s.now().UTC()

	if err := s.store.PutQueued(ctx, message); err != nil {
		return "", fmt.Errorf("%w: %v", ErrSmsDeliveryUnavailable, err)
	}
	if err := s.queue.Send(ctx, message); err != nil {
		updateErr := s.store.MarkEnqueueFailed(ctx, requestID, err.Error(), s.now().UTC())
		if updateErr != nil {
			err = errors.Join(err, updateErr)
		}
		return "", fmt.Errorf("%w: %v", ErrSmsDeliveryUnavailable, err)
	}
	return requestID, nil
}

func newVerificationCode() (string, error) {
	value, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", value.Int64()), nil
}

func cloneVariables(variables map[string]string) map[string]string {
	cloned := make(map[string]string, len(variables))
	for key, value := range variables {
		cloned[key] = value
	}
	return cloned
}
