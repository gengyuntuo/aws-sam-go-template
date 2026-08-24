package util

import (
	"bytes"
	"regexp"
	"testing"

	"github.com/google/uuid"
)

var base62Pattern = regexp.MustCompile(`^[0-9A-Za-z]+$`)

func TestNewUUIDVersionAndVariant(t *testing.T) {
	id, err := NewUUID()
	if err != nil {
		t.Fatalf("NewUUID() returned error: %v", err)
	}

	if id.Version() != 4 {
		t.Errorf("version = %d, want 4", id.Version())
	}
	if id.Variant() != uuid.RFC4122 {
		t.Errorf("variant = %v, want RFC4122", id.Variant())
	}
}

func TestNewUUIDBase62(t *testing.T) {
	s, err := NewUUIDBase62()
	if err != nil {
		t.Fatalf("NewUUIDBase62() returned error: %v", err)
	}

	if s == "" {
		t.Fatal("NewUUIDBase62() returned empty string")
	}
	if !base62Pattern.MatchString(s) {
		t.Errorf("NewUUIDBase62() = %q, contains non-Base62 characters", s)
	}
}

func TestNewUUIDBase62Uniqueness(t *testing.T) {
	seen := make(map[string]struct{}, 1000)
	for i := 0; i < 1000; i++ {
		s, err := NewUUIDBase62()
		if err != nil {
			t.Fatalf("NewUUIDBase62() returned error: %v", err)
		}
		if _, ok := seen[s]; ok {
			t.Fatalf("duplicate value generated: %q", s)
		}
		seen[s] = struct{}{}
	}
}

func TestBase62RoundTrip(t *testing.T) {
	id, err := NewUUID()
	if err != nil {
		t.Fatalf("NewUUID() returned error: %v", err)
	}

	encoded := Base62Encode(id[:])
	decoded, err := Base62Decode(encoded)
	if err != nil {
		t.Fatalf("Base62Decode(%q) returned error: %v", encoded, err)
	}

	if !bytes.Equal(decoded, id[:]) {
		t.Errorf("round-trip mismatch: got %x, want %x", decoded, id[:])
	}
}
