package option

import (
	"testing"
	"time"
)

func TestResolveRequestOptionsTimeoutAndIdempotency(t *testing.T) {
	t.Parallel()

	resolved, err := ResolveRequestOptions(
		WithMaxRetries(3),
		WithTimeout(2*time.Second),
		WithIdempotencyKey("abc-123"),
	)
	if err != nil {
		t.Fatalf("ResolveRequestOptions: %v", err)
	}
	if resolved.MaxRetries == nil || *resolved.MaxRetries != 3 {
		t.Fatalf("MaxRetries=%v want 3", resolved.MaxRetries)
	}
	if resolved.Timeout == nil || *resolved.Timeout != 2*time.Second {
		t.Fatalf("Timeout=%v want 2s", resolved.Timeout)
	}
	if resolved.IdempotencyKey == nil || *resolved.IdempotencyKey != "abc-123" {
		t.Fatalf("IdempotencyKey=%v want abc-123", resolved.IdempotencyKey)
	}
}

func TestWithTimeoutValidation(t *testing.T) {
	t.Parallel()

	_, err := ResolveRequestOptions(WithTimeout(0))
	if err == nil || err.Error() != "timeout must be > 0" {
		t.Fatalf("err=%v", err)
	}
}

func TestWithIdempotencyKeyValidation(t *testing.T) {
	t.Parallel()

	_, err := ResolveRequestOptions(WithIdempotencyKey("   "))
	if err == nil || err.Error() != "idempotency key is required" {
		t.Fatalf("err=%v", err)
	}
}
