package util

import (
	"testing"
)

func TestParseTokenMalformedReturnsError(t *testing.T) {
	if _, err := ParseToken("a-very-long-secret-key-for-testing-ok", "not-a-jwt-token"); err == nil {
		t.Fatal("malformed token should return error")
	}
}

