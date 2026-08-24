// Package util provides small helper utilities.
package util

import (
	"github.com/google/uuid"
	"github.com/jxskiss/base62"
)

// NewUUID generates a random RFC 4122 version 4 UUID.
func NewUUID() (uuid.UUID, error) {
	return uuid.NewRandom()
}

// NewUUIDBase62 generates a version 4 UUID and encodes its 16 raw bytes as a
// Base62 string.
func NewUUIDBase62() (string, error) {
	id, err := NewUUID()
	if err != nil {
		return "", err
	}

	return Base62Encode(id[:]), nil
}

// Base62Encode encodes the given bytes as a Base62 string.
func Base62Encode(data []byte) string {
	return base62.EncodeToString(data)
}

// Base62Decode decodes a Base62 string back into its raw bytes.
func Base62Decode(s string) ([]byte, error) {
	return base62.DecodeString(s)
}
