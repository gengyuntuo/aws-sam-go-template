package provider

import "fmt"

type ValidationError struct {
	Field   string
	Message string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("validation error: field=%s message=%s", e.Field, e.Message)
}

type HTTPError struct {
	StatusCode int
}

func (e HTTPError) Error() string {
	return fmt.Sprintf("http error: status=%d", e.StatusCode)
}

type DecodeError struct {
	Err error
}

func (e DecodeError) Error() string {
	if e.Err == nil {
		return "decode error"
	}
	return fmt.Sprintf("decode error: %v", e.Err)
}

func (e DecodeError) Unwrap() error {
	return e.Err
}

type VendorError struct {
	Code      string
	Message   string
	RequestID string
}

func (e VendorError) Error() string {
	return fmt.Sprintf("vendor error: code=%s message=%s request_id=%s", e.Code, e.Message, e.RequestID)
}
