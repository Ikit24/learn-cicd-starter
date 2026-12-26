package auth

import (
	"net/http"
	"testing"
)

func TestGetAPIKeyNoHeader(t *testing.T) {
	got, err := GetAPIKey(http.Header{})
	if err != ErrNoAuthHeaderIncluded {
		t.Errorf("expected %v, got %v", ErrNoAuthHeaderIncluded, err)
	}
	if got != "" {
		t.Errorf("expected empty key, got %q", got)
	}
}

func TestGetAPIKeyWithHeader(t *testing.T) {
	headers := http.Header{}
	headers.Set("Authorization", "ApiKey abc123")
	got, err := GetAPIKey(headers)
	if err != nil {
		t.Errorf("wrong input, %v", err)
	}
	want := "abc123"
	if got != want {
		t.Fatalf("expected: %q, got: %q", want, got)
	}
}
