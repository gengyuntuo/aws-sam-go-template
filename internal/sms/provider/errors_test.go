package provider

import (
	"errors"
	"strings"
	"testing"
)

func TestVendorErrorIncludesVendorResponse(t *testing.T) {
	err := VendorError{Code: "12", Message: "invalid template", RequestID: "req-1"}
	if !strings.Contains(err.Error(), "12") || !strings.Contains(err.Error(), "invalid template") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDecodeErrorUnwrapsCause(t *testing.T) {
	cause := errors.New("bad json")
	err := DecodeError{Err: cause}
	if !errors.Is(err, cause) {
		t.Fatalf("expected wrapped cause")
	}
}

func TestErrorTypesSupportErrorsAsWithValues(t *testing.T) {
	tests := []struct {
		name string
		err  error
	}{
		{name: "validation", err: ValidationError{Field: "phone", Message: "missing"}},
		{name: "http", err: HTTPError{StatusCode: 429}},
		{name: "decode", err: DecodeError{Err: errors.New("bad json")}},
		{name: "vendor", err: VendorError{Code: "12", Message: "invalid template", RequestID: "req-1"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			switch tt.name {
			case "validation":
				var got ValidationError
				if !errors.As(tt.err, &got) {
					t.Fatalf("expected errors.As to match ValidationError")
				}
			case "http":
				var got HTTPError
				if !errors.As(tt.err, &got) {
					t.Fatalf("expected errors.As to match HTTPError")
				}
			case "decode":
				var got DecodeError
				if !errors.As(tt.err, &got) {
					t.Fatalf("expected errors.As to match DecodeError")
				}
			case "vendor":
				var got VendorError
				if !errors.As(tt.err, &got) {
					t.Fatalf("expected errors.As to match VendorError")
				}
			}
		})
	}
}
