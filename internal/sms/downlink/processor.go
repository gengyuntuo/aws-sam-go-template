package downlink

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"aws-sam-gin/internal/repository"
	"aws-sam-gin/internal/sms/provider"
	"aws-sam-gin/internal/sms/provider/yuexin"

	"github.com/aws/aws-lambda-go/events"
)

type ProviderFactory interface {
	New(account repository.SmsProviderAccount) (provider.Provider, error)
}

type YuexinFactory struct {
	BaseURL    string
	HTTPClient *http.Client
}

func (f YuexinFactory) New(account repository.SmsProviderAccount) (provider.Provider, error) {
	return yuexin.New(yuexin.Config{
		BaseURL:  f.BaseURL,
		Name:     account.Name,
		Password: account.Password,
	}, f.HTTPClient)
}

type Processor struct {
	store      Store
	deliveries repository.SmsDeliveryRepository
	providers  ProviderFactory
	now        func() time.Time
}

func NewProcessor(
	store Store,
	deliveries repository.SmsDeliveryRepository,
	providers ProviderFactory,
) *Processor {
	return &Processor{
		store:      store,
		deliveries: deliveries,
		providers:  providers,
		now:        time.Now,
	}
}

func (p *Processor) ProcessMessage(ctx context.Context, message events.SQSMessage) error {
	var downlinkMessage Message
	if err := json.Unmarshal([]byte(message.Body), &downlinkMessage); err != nil {
		return fmt.Errorf("decode SMS downlink message: %w", err)
	}
	if err := validateMessage(downlinkMessage); err != nil {
		return err
	}

	if err := p.store.MarkProcessing(ctx, downlinkMessage.RequestID, p.now().UTC()); err != nil {
		return err
	}

	account, err := p.deliveries.GetProviderAccount(ctx, downlinkMessage.AccountID)
	if err != nil {
		return p.fail(ctx, downlinkMessage.RequestID, "", "", err, false)
	}
	smsProvider, err := p.providers.New(account)
	if err != nil {
		return p.fail(ctx, downlinkMessage.RequestID, "", "", err, true)
	}

	submission, err := send(ctx, smsProvider, downlinkMessage)
	if err != nil {
		var vendorErr provider.VendorError
		if errors.As(err, &vendorErr) {
			return p.fail(
				ctx,
				downlinkMessage.RequestID,
				vendorErr.Code,
				vendorErr.Message,
				err,
				true,
			)
		}
		var validationErr provider.ValidationError
		if errors.As(err, &validationErr) {
			return p.fail(ctx, downlinkMessage.RequestID, "", "", err, true)
		}
		return p.fail(ctx, downlinkMessage.RequestID, "", "", err, false)
	}

	if err := p.store.MarkSubmitted(
		ctx,
		downlinkMessage.RequestID,
		submission.RequestID,
		submission.Code,
		submission.Message,
		p.now().UTC(),
	); err != nil {
		return err
	}
	return nil
}

func send(ctx context.Context, smsProvider provider.Provider, message Message) (provider.Submission, error) {
	switch message.Kind {
	case KindBatch, KindVerification:
		return smsProvider.SendBatch(ctx, provider.BatchRequest{
			SignID:     message.SignID,
			TemplateID: message.TemplateID,
			Variables:  message.Variables,
			Phones:     message.Phones,
		})
	case KindPersonalized:
		messages := make([]provider.PointToPointMessage, len(message.Messages))
		for i, item := range message.Messages {
			messages[i] = provider.PointToPointMessage{
				Variables: item.Variables,
				Phones:    []string{item.Phone},
			}
		}
		return smsProvider.SendPointToPoint(ctx, provider.PointToPointRequest{
			SignID:     message.SignID,
			TemplateID: message.TemplateID,
			Messages:   messages,
		})
	default:
		return provider.Submission{}, fmt.Errorf("unsupported SMS downlink kind: %s", message.Kind)
	}
}

func validateMessage(message Message) error {
	if message.RequestID == "" || message.AccountID == 0 || message.SignID == "" || message.TemplateID == "" {
		return fmt.Errorf("invalid SMS downlink message")
	}
	switch message.Kind {
	case KindBatch, KindVerification:
		if len(message.Phones) == 0 {
			return fmt.Errorf("invalid SMS downlink message: phones are required")
		}
	case KindPersonalized:
		if len(message.Messages) == 0 {
			return fmt.Errorf("invalid SMS downlink message: messages are required")
		}
	default:
		return fmt.Errorf("invalid SMS downlink message kind: %s", message.Kind)
	}
	return nil
}

func (p *Processor) fail(
	ctx context.Context,
	requestID string,
	providerCode string,
	providerMessage string,
	processErr error,
	terminal bool,
) error {
	if err := p.store.MarkFailed(
		ctx,
		requestID,
		providerCode,
		providerMessage,
		processErr.Error(),
		p.now().UTC(),
	); err != nil {
		return errors.Join(processErr, err)
	}
	if terminal {
		return nil
	}
	return processErr
}
