package trafficmind

import (
	"net/http"
	"testing"
	"time"
)

func TestNewValidatesCredentials(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		apiKey   string
		apiEmail string
		wantErr  string
	}{
		{
			name:     "missing api key",
			apiKey:   "",
			apiEmail: "user@example.com",
			wantErr:  "api key is required",
		},
		{
			name:     "missing api email",
			apiKey:   "test-key",
			apiEmail: "",
			wantErr:  "api email is required",
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			c, err := New(tt.apiKey, tt.apiEmail)
			if err == nil || err.Error() != tt.wantErr {
				t.Fatalf("err=%v want %q", err, tt.wantErr)
			}
			if c != nil {
				t.Fatalf("client should be nil on error")
			}
		})
	}
}

func TestNewValidatesBaseURL(t *testing.T) {
	t.Parallel()

	c, err := New("test-key", "user@example.com", WithBaseURL("api.local"))
	if err == nil || err.Error() != "invalid base url: must include scheme and host" {
		t.Fatalf("err=%v", err)
	}
	if c != nil {
		t.Fatalf("client should be nil on error")
	}
}

func TestNewRejectsNilHTTPClient(t *testing.T) {
	t.Parallel()

	c, err := New("test-key", "user@example.com", WithHTTPClient(nil))
	if err == nil || err.Error() != "http client cannot be nil" {
		t.Fatalf("err=%v", err)
	}
	if c != nil {
		t.Fatalf("client should be nil on error")
	}
}

func TestNewValidatesMaxRetries(t *testing.T) {
	t.Parallel()

	c, err := New("test-key", "user@example.com", WithMaxRetries(-1))
	if err == nil || err.Error() != "max retries must be >= 0" {
		t.Fatalf("err=%v", err)
	}
	if c != nil {
		t.Fatalf("client should be nil on error")
	}
}

func TestWithHTTPClientAllowsCustomClient(t *testing.T) {
	t.Parallel()

	c, err := New("test-key", "user@example.com", WithHTTPClient(&http.Client{}))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if c == nil {
		t.Fatalf("client is nil")
	}
}

func TestNewIgnoresNilOption(t *testing.T) {
	t.Parallel()

	c, err := New("test-key", "user@example.com", nil, WithUserAgent("test-agent"))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if c == nil {
		t.Fatalf("client is nil")
	}
}

func TestNewAcceptsHooksOption(t *testing.T) {
	t.Parallel()

	h := &testHookAdapter{}
	c, err := New("test-key", "user@example.com", WithHooks(h))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if c == nil {
		t.Fatalf("client is nil")
	}
}

type testHookAdapter struct{}

func (h *testHookAdapter) OnRequest(_ *http.Request) {}

func (h *testHookAdapter) OnResponse(_ *http.Request, _ *http.Response, _ error, _ time.Duration) {
}

var _ Hook = (*testHookAdapter)(nil)
