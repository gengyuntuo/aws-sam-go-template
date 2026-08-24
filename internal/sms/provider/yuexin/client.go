package yuexin

import (
	"context"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-resty/resty/v2"

	"aws-sam-gin/internal/sms/provider"
)

var passwordRe = regexp.MustCompile(`^[0-9a-f]{32}$`)

// Config holds the Yuexin SMS provider configuration.
type Config struct {
	BaseURL  string
	Name     string
	Password string
}

// Client sends SMS messages via the Yuexin HTTP API.
type Client struct {
	baseURL  *url.URL
	name     string
	password string
	rest     *resty.Client
	now      func() time.Time
}

// New constructs a Client from cfg. A nil httpClient uses a 10-second timeout.
func New(config Config, httpClient *http.Client) (*Client, error) {
	if config.BaseURL == "" {
		return nil, provider.ValidationError{Field: "BaseURL", Message: "must not be empty"}
	}
	u, err := url.ParseRequestURI(config.BaseURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, provider.ValidationError{Field: "BaseURL", Message: "must be a valid HTTP or HTTPS URL with a host"}
	}
	if config.Name == "" {
		return nil, provider.ValidationError{Field: "Name", Message: "must not be empty"}
	}
	if !passwordRe.MatchString(config.Password) {
		return nil, provider.ValidationError{Field: "Password", Message: "must be a 32-character lowercase hex string"}
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 10 * time.Second}
	}
	rest := resty.NewWithClient(httpClient).
		SetHeader("Content-Type", "application/json")
	return &Client{
		baseURL:  u,
		name:     config.Name,
		password: config.Password,
		rest:     rest,
		now:      time.Now,
	}, nil
}

func md5Hex(s string) string {
	return fmt.Sprintf("%x", md5.Sum([]byte(s)))
}

// vendorError maps a non-success submission response to a provider.VendorError,
// falling back to the documented code description when the API omits a message.
func vendorError(resp response) provider.VendorError {
	message := resp.Message
	if message == "" {
		message = ReqCodeMessage(resp.Code)
	}
	return provider.VendorError{
		Code:      resp.Code,
		Message:   message,
		RequestID: resp.RequestID,
	}
}

func (c *Client) endpoint(path string) string {
	endpoint := *c.baseURL
	endpoint.Path = strings.TrimRight(endpoint.Path, "/") + "/" + path
	endpoint.RawPath = ""
	return endpoint.String()
}

// SendBatch sends a batch SMS request to the Yuexin API.
func (c *Client) SendBatch(ctx context.Context, req provider.BatchRequest) (provider.Submission, error) {
	if req.SignID == "" {
		return provider.Submission{}, provider.ValidationError{Field: "SignID", Message: "must not be empty"}
	}
	if req.TemplateID == "" {
		return provider.Submission{}, provider.ValidationError{Field: "TemplateID", Message: "must not be empty"}
	}
	if len(req.Variables) == 0 {
		return provider.Submission{}, provider.ValidationError{Field: "Variables", Message: "must not be empty"}
	}
	if len(req.Phones) == 0 {
		return provider.Submission{}, provider.ValidationError{Field: "Phones", Message: "must not be empty"}
	}
	for _, phone := range req.Phones {
		if strings.TrimSpace(phone) == "" {
			return provider.Submission{}, provider.ValidationError{Field: "Phones", Message: "must not contain empty entries"}
		}
	}
	if len(req.Phones) > 100 {
		return provider.Submission{}, provider.ValidationError{Field: "Phones", Message: "must not exceed 100"}
	}
	if utf8.RuneCountInString(req.Extend) > 64 {
		return provider.Submission{}, provider.ValidationError{Field: "Extend", Message: "must not exceed 64 characters"}
	}

	now := c.now()
	mttime := now.Format("20060102150405")
	pwd := md5Hex(c.password + mttime)

	body := batchRequest{
		Name:       c.name,
		Password:   pwd,
		SubmitTime: mttime,
		SignID:     req.SignID,
		TemplateID: req.TemplateID,
		Variables:  req.Variables,
		Phones:     strings.Join(req.Phones, ","),
		SubID:      req.SubID,
		Extend:     req.Extend,
	}

	var resp response
	if err := c.postJSON(ctx, c.endpoint("HttpSmsTmptMt"), body, &resp); err != nil {
		return provider.Submission{}, err
	}
	if !IsSubmitSuccess(resp.Code) {
		return provider.Submission{}, vendorError(resp)
	}
	return provider.Submission{
		RequestID: resp.RequestID,
		Code:      resp.Code,
		Message:   resp.Message,
	}, nil
}

var _ provider.Provider = (*Client)(nil)

// SendPointToPoint sends individual per-recipient SMS messages via the Yuexin API.
func (c *Client) SendPointToPoint(ctx context.Context, req provider.PointToPointRequest) (provider.Submission, error) {
	if req.SignID == "" {
		return provider.Submission{}, provider.ValidationError{Field: "SignID", Message: "must not be empty"}
	}
	if req.TemplateID == "" {
		return provider.Submission{}, provider.ValidationError{Field: "TemplateID", Message: "must not be empty"}
	}
	if len(req.Messages) == 0 {
		return provider.Submission{}, provider.ValidationError{Field: "Messages", Message: "must not be empty"}
	}
	if utf8.RuneCountInString(req.Extend) > 64 {
		return provider.Submission{}, provider.ValidationError{Field: "Extend", Message: "must not exceed 64 characters"}
	}

	msgs := make([]pointToPointMessage, 0, len(req.Messages))
	for i, m := range req.Messages {
		if len(m.Variables) == 0 {
			return provider.Submission{}, provider.ValidationError{Field: fmt.Sprintf("Messages[%d].Variables", i), Message: "must not be empty"}
		}
		if len(m.Phones) == 0 {
			return provider.Submission{}, provider.ValidationError{Field: fmt.Sprintf("Messages[%d].Phones", i), Message: "must not be empty"}
		}
		if len(m.Phones) > 100 {
			return provider.Submission{}, provider.ValidationError{Field: fmt.Sprintf("Messages[%d].Phones", i), Message: "must not exceed 100"}
		}
		for _, phone := range m.Phones {
			if strings.TrimSpace(phone) == "" {
				return provider.Submission{}, provider.ValidationError{Field: fmt.Sprintf("Messages[%d].Phones", i), Message: "must not contain empty entries"}
			}
		}
		msgs = append(msgs, pointToPointMessage{
			Variables: m.Variables,
			Phones:    strings.Join(m.Phones, ","),
		})
	}

	now := c.now()
	mttime := now.Format("20060102150405")
	pwd := md5Hex(c.password + mttime)

	body := pointToPointRequest{
		Name:       c.name,
		Password:   pwd,
		SubmitTime: mttime,
		SignID:     req.SignID,
		TemplateID: req.TemplateID,
		Messages:   msgs,
		SubID:      req.SubID,
		Extend:     req.Extend,
	}

	var resp response
	if err := c.postJSON(ctx, c.endpoint("HttpSmsTmptP2PMt"), body, &resp); err != nil {
		return provider.Submission{}, err
	}
	if !IsSubmitSuccess(resp.Code) {
		return provider.Submission{}, vendorError(resp)
	}
	return provider.Submission{
		RequestID: resp.RequestID,
		Code:      resp.Code,
		Message:   resp.Message,
	}, nil
}

func (c *Client) postJSON(ctx context.Context, endpoint string, body any, out any) error {
	resp, err := c.rest.R().
		SetContext(ctx).
		SetBody(body).
		Post(endpoint)
	if err != nil {
		return fmt.Errorf("perform request: %w", err)
	}

	if resp.StatusCode() < 200 || resp.StatusCode() > 299 {
		return fmt.Errorf("unexpected response status: %w", provider.HTTPError{StatusCode: resp.StatusCode()})
	}
	if err := json.Unmarshal(resp.Body(), out); err != nil {
		return fmt.Errorf("decode response: %w", provider.DecodeError{Err: err})
	}
	return nil
}
