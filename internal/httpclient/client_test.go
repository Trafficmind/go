package httpclient

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/trafficmind/go/option"
	"github.com/trafficmind/go/types"
)

func newTestClient(t *testing.T, handler http.HandlerFunc, cfg Config) *Client {
	t.Helper()

	srv := httptest.NewTLSServer(handler)
	t.Cleanup(srv.Close)

	cfg.BaseURL = srv.URL
	cfg.HTTP = srv.Client()
	cfg.HTTPClientSet = true
	if cfg.APIEmail == "" {
		cfg.APIEmail = "user@example.com"
	}
	if cfg.APIKey == "" {
		cfg.APIKey = "test-key"
	}

	c, err := New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return c
}

func TestDoRetriesByDefault(t *testing.T) {
	var attempts int32
	c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		n := atomic.AddInt32(&attempts, 1)
		if n <= 2 {
			http.Error(w, `{"errors":[{"message":"temporary"}]}`, http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"success":true}`)
	}, Config{})

	req, err := c.NewRequest(context.Background(), http.MethodGet, "/public/v1/test", nil, nil)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	var out struct {
		Success bool `json:"success"`
	}
	if err := c.Do(req, &out); err != nil {
		t.Fatalf("Do: %v", err)
	}
	if !out.Success {
		t.Fatalf("unexpected response: %+v", out)
	}
	if got := atomic.LoadInt32(&attempts); got != 3 {
		t.Fatalf("attempts=%d want 3", got)
	}
}

func TestDoMaxRetriesZeroDisablesRetries(t *testing.T) {
	var attempts int32
	c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&attempts, 1)
		http.Error(w, `{"errors":[{"message":"temporary"}]}`, http.StatusInternalServerError)
	}, Config{
		MaxRetries:    0,
		MaxRetriesSet: true,
	})

	req, err := c.NewRequest(context.Background(), http.MethodGet, "/public/v1/test", nil, nil)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	if err := c.Do(req, nil); err == nil {
		t.Fatalf("expected error")
	}
	if got := atomic.LoadInt32(&attempts); got != 1 {
		t.Fatalf("attempts=%d want 1", got)
	}
}

func TestDoRetries429RespectsRetryAfter(t *testing.T) {
	var attempts int32
	c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		n := atomic.AddInt32(&attempts, 1)
		if n == 1 {
			w.Header().Set("Retry-After", "1")
			http.Error(w, `{"errors":[{"message":"rate limited"}]}`, http.StatusTooManyRequests)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"success":true}`)
	}, Config{
		MaxRetries:    1,
		MaxRetriesSet: true,
	})

	req, err := c.NewRequest(context.Background(), http.MethodGet, "/public/v1/test", nil, nil)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}

	start := time.Now()
	var out struct {
		Success bool `json:"success"`
	}
	if err := c.Do(req, &out); err != nil {
		t.Fatalf("Do: %v", err)
	}
	elapsed := time.Since(start)
	if elapsed < 900*time.Millisecond {
		t.Fatalf("elapsed=%v want >= 900ms", elapsed)
	}
	if got := atomic.LoadInt32(&attempts); got != 2 {
		t.Fatalf("attempts=%d want 2", got)
	}
}

func TestNewRejectsInvalidEmailAtSignOnly(t *testing.T) {
	t.Parallel()

	c, err := New(Config{
		APIEmail: "@",
		APIKey:   "test-key",
	})
	if err == nil || !strings.Contains(err.Error(), "api email is invalid") {
		t.Fatalf("err=%v", err)
	}
	if c != nil {
		t.Fatalf("client should be nil on error")
	}
}

func TestDefaultHTTPClientSetsTLSMinVersion12(t *testing.T) {
	t.Parallel()

	c, err := New(Config{
		APIEmail: "user@example.com",
		APIKey:   "test-key",
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	tr, ok := c.http.Transport.(*http.Transport)
	if !ok {
		t.Fatalf("transport type = %T, want *http.Transport", c.http.Transport)
	}
	if tr.TLSClientConfig == nil {
		t.Fatalf("TLSClientConfig is nil")
	}
	if tr.TLSClientConfig.MinVersion < tls.VersionTLS12 {
		t.Fatalf("MinVersion=%d want >= %d", tr.TLSClientConfig.MinVersion, tls.VersionTLS12)
	}
}

func TestRetryAfterDelayHugeSecondsClamped(t *testing.T) {
	t.Parallel()

	res := &http.Response{
		StatusCode: http.StatusTooManyRequests,
		Header:     make(http.Header),
	}
	res.Header.Set("Retry-After", "9999999999999999999")

	d, ok := retryAfterDelay(res, time.Now())
	if !ok {
		t.Fatalf("expected Retry-After to be accepted")
	}
	if d != retryMaxDelay {
		t.Fatalf("delay=%v want %v", d, retryMaxDelay)
	}
}

func TestStringersRedactCredentials(t *testing.T) {
	t.Parallel()

	cfg := Config{
		BaseURL:   "https://api.example.test",
		APIEmail:  "user@example.com",
		APIKey:    "super-secret",
		UserAgent: "ua",
	}
	for _, s := range []string{
		fmt.Sprint(cfg),
		fmt.Sprintf("%#v", cfg),
	} {
		if strings.Contains(s, "super-secret") || strings.Contains(s, "user@example.com") {
			t.Fatalf("config string leaks credentials: %s", s)
		}
	}

	c, err := New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	for _, s := range []string{
		fmt.Sprint(c),
		fmt.Sprintf("%#v", c),
	} {
		if strings.Contains(s, "super-secret") || strings.Contains(s, "user@example.com") {
			t.Fatalf("client string leaks credentials: %s", s)
		}
	}
}

func TestRetryBackoffEdgeCases(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		attempt int
		want    time.Duration
	}{
		{name: "first attempt", attempt: 0, want: 100 * time.Millisecond},
		{name: "second attempt", attempt: 1, want: 200 * time.Millisecond},
		{name: "clamped high attempt", attempt: 21, want: retryMaxDelay},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := retryBackoff(tt.attempt)
			if got != tt.want {
				t.Fatalf("retryBackoff(%d)=%v want %v", tt.attempt, got, tt.want)
			}
		})
	}
}

func TestDoContextTimeout(t *testing.T) {
	t.Parallel()

	c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(120 * time.Millisecond)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"success":true}`)
	}, Config{
		MaxRetries:    0,
		MaxRetriesSet: true,
	})

	req, err := c.NewRequest(context.Background(), http.MethodGet, "/public/v1/test", nil, nil)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	err = c.Do(req, nil, option.WithTimeout(20*time.Millisecond))
	if err == nil {
		t.Fatalf("expected timeout error")
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err=%v want context deadline exceeded", err)
	}
}

func TestDoContextCancellation(t *testing.T) {
	t.Parallel()

	c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(120 * time.Millisecond)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"success":true}`)
	}, Config{
		MaxRetries:    0,
		MaxRetriesSet: true,
	})

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	req, err := c.NewRequest(ctx, http.MethodGet, "/public/v1/test", nil, nil)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	err = c.Do(req, nil)
	if err == nil {
		t.Fatalf("expected cancellation error")
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err=%v want context canceled", err)
	}
}

func TestDoSetsIdempotencyKeyForPost(t *testing.T) {
	t.Parallel()

	var got string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("Idempotency-Key")
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"success":true}`)
	}, Config{
		MaxRetries:    0,
		MaxRetriesSet: true,
	})

	req, err := c.NewRequest(context.Background(), http.MethodPost, "/public/v1/test", nil, map[string]string{"k": "v"})
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	if err := c.Do(req, nil, option.WithIdempotencyKey("req-123")); err != nil {
		t.Fatalf("Do: %v", err)
	}
	if got != "req-123" {
		t.Fatalf("Idempotency-Key=%q want req-123", got)
	}
}

type testHook struct {
	requests  int32
	responses int32
}

func (h *testHook) OnRequest(_ *http.Request) {
	atomic.AddInt32(&h.requests, 1)
}

func (h *testHook) OnResponse(_ *http.Request, _ *http.Response, _ error, _ time.Duration) {
	atomic.AddInt32(&h.responses, 1)
}

func TestHooksInvokedForRequestLifecycle(t *testing.T) {
	t.Parallel()

	hook := &testHook{}
	c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"success":true}`)
	}, Config{
		Hooks: []Hook{hook},
	})

	req, err := c.NewRequest(context.Background(), http.MethodGet, "/public/v1/test", nil, nil)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	if err := c.Do(req, nil); err != nil {
		t.Fatalf("Do: %v", err)
	}
	if atomic.LoadInt32(&hook.requests) != 1 {
		t.Fatalf("requests=%d want 1", hook.requests)
	}
	if atomic.LoadInt32(&hook.responses) != 1 {
		t.Fatalf("responses=%d want 1", hook.responses)
	}
}

type timeoutNetErr struct{}

func (e timeoutNetErr) Error() string   { return "timeout" }
func (e timeoutNetErr) Timeout() bool   { return true }
func (e timeoutNetErr) Temporary() bool { return true }

func TestShouldRetryError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	if !shouldRetryError(ctx, timeoutNetErr{}) {
		t.Fatalf("timeout errors should be retryable")
	}
	if !shouldRetryError(ctx, io.EOF) {
		t.Fatalf("io.EOF should be retryable")
	}
	if !shouldRetryError(ctx, syscall.ECONNRESET) {
		t.Fatalf("ECONNRESET should be retryable")
	}
	if shouldRetryError(ctx, context.Canceled) {
		t.Fatalf("context.Canceled should not be retryable")
	}

	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()
	if shouldRetryError(canceledCtx, timeoutNetErr{}) {
		t.Fatalf("errors on canceled context should not be retryable")
	}
}

func TestRequestForAttempt(t *testing.T) {
	t.Parallel()

	u, _ := url.Parse("https://example.com/public/v1/test")
	req := &http.Request{
		Method: http.MethodPost,
		URL:    u,
		Header: make(http.Header),
		Body:   io.NopCloser(strings.NewReader(`{"a":1}`)),
	}
	_, err := requestForAttempt(req, 1)
	if err == nil || !strings.Contains(err.Error(), "request body is not replayable") {
		t.Fatalf("err=%v", err)
	}

	req.GetBody = func() (io.ReadCloser, error) {
		return io.NopCloser(strings.NewReader(`{"a":1}`)), nil
	}
	cloned, err := requestForAttempt(req, 1)
	if err != nil {
		t.Fatalf("requestForAttempt: %v", err)
	}
	b, _ := io.ReadAll(cloned.Body)
	if string(b) != `{"a":1}` {
		t.Fatalf("body=%q", b)
	}
}

func TestDecodeResponse(t *testing.T) {
	t.Parallel()

	req, err := http.NewRequest(http.MethodGet, "https://example.com/public/v1/test", nil)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}

	var s string
	res := &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(`"hello"`)),
	}
	if err := decodeResponse(req, res, &s); err != nil {
		t.Fatalf("decodeResponse json string: %v", err)
	}
	if s != "hello" {
		t.Fatalf("string=%q want hello", s)
	}

	s = ""
	res = &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(`plain`)),
	}
	if err := decodeResponse(req, res, &s); err != nil {
		t.Fatalf("decodeResponse plain string: %v", err)
	}
	if s != "plain" {
		t.Fatalf("string=%q want plain", s)
	}

	var payload struct {
		Success bool `json:"success"`
	}
	res = &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(`{"success":true}`)),
	}
	if err := decodeResponse(req, res, &payload); err != nil {
		t.Fatalf("decodeResponse struct: %v", err)
	}
	if !payload.Success {
		t.Fatalf("success should be true")
	}

	res = &http.Response{
		StatusCode: http.StatusBadRequest,
		Body:       io.NopCloser(strings.NewReader(`{"status":{"code":"BAD_REQUEST","message":"bad request"},"error":{"type":"validation","message":"bad","details":[{"field":"name","message":"invalid"}]}}`)),
	}
	err = decodeResponse(req, res, nil)
	if err == nil {
		t.Fatalf("expected api error")
	}
	var apiErr *types.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *types.APIError, got %T", err)
	}
}

func TestRetryAfterDelayDateHeader(t *testing.T) {
	t.Parallel()

	now := time.Now().UTC()
	res := &http.Response{
		StatusCode: http.StatusTooManyRequests,
		Header:     make(http.Header),
	}
	res.Header.Set("Retry-After", now.Add(2*time.Second).Format(http.TimeFormat))

	d, ok := retryAfterDelay(res, now)
	if !ok {
		t.Fatalf("expected Retry-After date to be accepted")
	}
	if d <= 0 {
		t.Fatalf("delay should be positive, got %v", d)
	}
}

func TestNewAPIErrorSanitizesRequestHeaders(t *testing.T) {
	t.Parallel()

	req, err := http.NewRequest(http.MethodGet, "https://example.com/public/v1/test", bytes.NewReader(nil))
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	req.Header.Set("X-Access-Key", "secret")
	req.Header.Set("X-Access-User", "user@example.com")

	res := &http.Response{StatusCode: http.StatusUnauthorized}
	err = newAPIError(http.StatusUnauthorized, req, res, []byte(`{"status":{"code":"FORBIDDEN","message":"forbidden"},"meta":{"request_id":"req-123","timestamp":"2026-03-12T00:00:00Z"},"error":{"type":"forbidden","message":"forbidden"}}`))
	var apiErr *types.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *types.APIError")
	}
	if got := apiErr.Request.Header.Get("X-Access-Key"); got != "" {
		t.Fatalf("X-Access-Key should be removed, got %q", got)
	}
	if got := apiErr.Request.Header.Get("X-Access-User"); got != "" {
		t.Fatalf("X-Access-User should be removed, got %q", got)
	}
	if apiErr.Meta.RequestID != "req-123" {
		t.Fatalf("request_id=%q want req-123", apiErr.Meta.RequestID)
	}
}
