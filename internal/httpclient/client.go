package httpclient

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/mail"
	"net/url"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/trafficmind/go/option"
	"github.com/trafficmind/go/types"
)

const defaultBaseURL = "https://api.trafficmind.com"
const defaultUserAgent = "trafficmind-go-sdk/0.1.0"
const defaultMaxRetries = 2
const retryBaseDelay = 100 * time.Millisecond
const retryMaxDelay = 30 * time.Second

// Hook provides request/response lifecycle callbacks.
type Hook interface {
	OnRequest(req *http.Request)
	OnResponse(req *http.Request, res *http.Response, err error, duration time.Duration)
}

// Config configures the HTTP client used by the SDK.
type Config struct {
	// BaseURL overrides the default API endpoint.
	BaseURL string
	// APIEmail is the account email used for authentication.
	APIEmail string
	// APIKey is the API key used for authentication.
	APIKey string
	// UserAgent overrides the default User-Agent header.
	UserAgent string
	// HTTP overrides the default http.Client.
	HTTP *http.Client
	// HTTPClientSet reports whether HTTP was explicitly configured.
	HTTPClientSet bool
	// MaxRetries overrides the default number of retries for retryable requests.
	MaxRetries int
	// MaxRetriesSet reports whether MaxRetries was explicitly configured.
	MaxRetriesSet bool
	// Hooks are called for request/response lifecycle events.
	Hooks []Hook
}

// Client performs HTTP requests and handles auth, encoding/decoding, and errors.
type Client struct {
	baseURL    *url.URL
	apiEmail   string
	apiKey     string
	userAgent  string
	http       *http.Client
	maxRetries int
	hooks      []Hook
}

// New constructs a Client with sane defaults.
func New(cfg Config) (*Client, error) {
	if strings.TrimSpace(cfg.APIEmail) == "" {
		return nil, errors.New("api email is required")
	}
	if !isValidAPIEmail(cfg.APIEmail) {
		return nil, errors.New("api email is invalid")
	}
	if strings.TrimSpace(cfg.APIKey) == "" {
		return nil, errors.New("api key is required")
	}

	base := strings.TrimSpace(cfg.BaseURL)
	if base == "" {
		base = defaultBaseURL
	}
	u, err := url.Parse(base)
	if err != nil {
		return nil, fmt.Errorf("invalid base url: %w", err)
	}
	if u.Scheme == "" || u.Host == "" {
		return nil, errors.New("invalid base url: must include scheme and host")
	}
	if u.Scheme != "https" {
		return nil, errors.New("invalid base url: must use HTTPS to protect credentials in transit")
	}

	if cfg.HTTPClientSet && cfg.HTTP == nil {
		return nil, errors.New("http client cannot be nil")
	}

	hc := cfg.HTTP
	if hc == nil {
		hc = defaultHTTPClient()
	}

	ua := strings.TrimSpace(cfg.UserAgent)
	if ua == "" {
		ua = defaultUserAgent
	}

	maxRetries := defaultMaxRetries
	if cfg.MaxRetriesSet {
		maxRetries = cfg.MaxRetries
	}
	if maxRetries < 0 {
		return nil, errors.New("max retries must be >= 0")
	}
	hooks := make([]Hook, 0, len(cfg.Hooks))
	for _, hook := range cfg.Hooks {
		if hook != nil {
			hooks = append(hooks, hook)
		}
	}

	return &Client{
		baseURL:    u,
		apiEmail:   cfg.APIEmail,
		apiKey:     cfg.APIKey,
		userAgent:  ua,
		http:       hc,
		maxRetries: maxRetries,
		hooks:      hooks,
	}, nil
}

func defaultHTTPClient() *http.Client {
	tr, _ := http.DefaultTransport.(*http.Transport)
	if tr == nil {
		return &http.Client{Timeout: 30 * time.Second}
	}
	cloned := tr.Clone()
	if cloned.TLSClientConfig == nil {
		cloned.TLSClientConfig = &tls.Config{}
	}
	if cloned.TLSClientConfig.MinVersion < tls.VersionTLS12 {
		cloned.TLSClientConfig.MinVersion = tls.VersionTLS12
	}
	return &http.Client{
		Timeout:   30 * time.Second,
		Transport: cloned,
	}
}

func isValidAPIEmail(v string) bool {
	v = strings.TrimSpace(v)
	if v == "" || strings.Count(v, "@") != 1 {
		return false
	}
	addr, err := mail.ParseAddress(v)
	if err != nil || addr == nil || addr.Address != v {
		return false
	}
	local, domain, ok := strings.Cut(v, "@")
	return ok && local != "" && domain != ""
}

// NewRequest builds an HTTP request with auth headers and optional query/body.
func (c *Client) NewRequest(ctx context.Context, method, path string, query url.Values, body any) (*http.Request, error) {
	rel, err := url.Parse(path)
	if err != nil {
		return nil, fmt.Errorf("invalid path: %w", err)
	}
	u := c.baseURL.ResolveReference(rel)
	if len(query) > 0 {
		u.RawQuery = query.Encode()
	}

	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshal request body: %w", err)
		}
		rdr = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, u.String(), rdr)
	if err != nil {
		return nil, fmt.Errorf("new request: %w", err)
	}

	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Access-User", c.apiEmail)
	req.Header.Set("X-Access-Key", c.apiKey)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return req, nil
}

// Do executes request and unmarshals JSON response into out (if not nil).
func (c *Client) Do(req *http.Request, out any, opts ...option.RequestOption) error {
	resolvedOpts, err := option.ResolveRequestOptions(opts...)
	if err != nil {
		return err
	}
	if resolvedOpts.Timeout != nil || resolvedOpts.IdempotencyKey != nil {
		req = req.Clone(req.Context())
	}
	if resolvedOpts.Timeout != nil {
		ctx, cancel := context.WithTimeout(req.Context(), *resolvedOpts.Timeout)
		defer cancel()
		req = req.Clone(ctx)
	}
	if resolvedOpts.IdempotencyKey != nil && (req.Method == http.MethodPost || req.Method == http.MethodDelete) {
		req.Header.Set("Idempotency-Key", *resolvedOpts.IdempotencyKey)
	}

	maxRetries := c.maxRetries
	if resolvedOpts.MaxRetries != nil {
		maxRetries = *resolvedOpts.MaxRetries
	}

	retryableMethod := isRetryableMethod(req.Method)
	for attempt := 0; ; attempt++ {
		attemptReq, err := requestForAttempt(req, attempt)
		if err != nil {
			return err
		}

		start := time.Now()
		for _, hook := range c.hooks {
			hook.OnRequest(attemptReq)
		}
		res, err := c.http.Do(attemptReq)
		for _, hook := range c.hooks {
			hook.OnResponse(attemptReq, res, err, time.Since(start))
		}
		if err != nil {
			if attempt >= maxRetries || !retryableMethod || !shouldRetryError(req.Context(), err) {
				return err
			}
			if err := sleepWithContext(req.Context(), retryBackoff(attempt)); err != nil {
				return err
			}
			continue
		}

		if attempt < maxRetries && retryableMethod && shouldRetryStatus(res.StatusCode) {
			delay := retryBackoff(attempt)
			if raDelay, ok := retryAfterDelay(res, time.Now()); ok {
				delay = raDelay
			}
			drainAndClose(res.Body)
			if err := sleepWithContext(req.Context(), delay); err != nil {
				return err
			}
			continue
		}

		return decodeResponse(attemptReq, res, out)
	}
}

func decodeResponse(req *http.Request, res *http.Response, out any) error {
	defer func() {
		_, _ = io.Copy(io.Discard, res.Body)
		_ = res.Body.Close()
	}()

	const maxResponseBodySize = 10 * 1024 * 1024 // 10 MB
	bodyBytes, err := io.ReadAll(io.LimitReader(res.Body, maxResponseBodySize))
	if err != nil {
		return fmt.Errorf("read response body: %w", err)
	}

	if res.StatusCode < 200 || res.StatusCode > 299 {
		return newAPIError(res.StatusCode, req, res, bodyBytes)
	}

	if out == nil {
		return nil
	}

	// Some endpoints return either JSON string or plain text.
	if s, ok := out.(*string); ok {
		var v string
		if err := json.Unmarshal(bodyBytes, &v); err == nil {
			*s = v
			return nil
		}
		*s = strings.TrimSpace(string(bodyBytes))
		return nil
	}

	if len(bodyBytes) == 0 {
		return nil
	}

	if err := json.Unmarshal(bodyBytes, out); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}

func requestForAttempt(req *http.Request, attempt int) (*http.Request, error) {
	if attempt == 0 {
		return req, nil
	}

	cloned := req.Clone(req.Context())
	if req.Body == nil || req.Body == http.NoBody {
		return cloned, nil
	}
	if req.GetBody == nil {
		return nil, errors.New("request body is not replayable")
	}
	body, err := req.GetBody()
	if err != nil {
		return nil, fmt.Errorf("recreate request body: %w", err)
	}
	cloned.Body = body
	return cloned, nil
}

func isRetryableMethod(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	default:
		return false
	}
}

func shouldRetryStatus(status int) bool {
	switch status {
	case http.StatusTooManyRequests, http.StatusInternalServerError, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return true
	default:
		return false
	}
}

func shouldRetryError(ctx context.Context, err error) bool {
	if errors.Is(err, context.Canceled) {
		return false
	}
	if ctx != nil && ctx.Err() != nil {
		return false
	}

	var netErr net.Error
	if errors.As(err, &netErr) {
		if netErr.Timeout() {
			return true
		}
	}

	// Retry transient transport failures commonly seen on broken TCP connections.
	switch {
	case errors.Is(err, io.EOF),
		errors.Is(err, io.ErrUnexpectedEOF),
		errors.Is(err, syscall.ECONNRESET),
		errors.Is(err, syscall.ECONNABORTED),
		errors.Is(err, syscall.EPIPE):
		return true
	default:
		return false
	}
}

func retryBackoff(attempt int) time.Duration {
	const maxShift = 20 // prevent integer overflow at high attempt counts
	if attempt > maxShift {
		return retryMaxDelay
	}
	delay := retryBaseDelay << attempt
	if delay > retryMaxDelay {
		return retryMaxDelay
	}
	return delay
}

func retryAfterDelay(res *http.Response, now time.Time) (time.Duration, bool) {
	if res == nil {
		return 0, false
	}
	if res.StatusCode != http.StatusTooManyRequests && res.StatusCode != http.StatusServiceUnavailable {
		return 0, false
	}
	v := strings.TrimSpace(res.Header.Get("Retry-After"))
	if v == "" {
		return 0, false
	}

	if secs, err := strconv.ParseUint(v, 10, 64); err == nil {
		if secs == 0 {
			return 0, false
		}
		maxSecs := uint64(retryMaxDelay / time.Second)
		if secs > maxSecs {
			return retryMaxDelay, true
		}
		return time.Duration(secs) * time.Second, true
	}

	t, err := http.ParseTime(v)
	if err != nil {
		return 0, false
	}
	d := t.Sub(now)
	if d <= 0 {
		return 0, false
	}
	if d > retryMaxDelay {
		return retryMaxDelay, true
	}
	return d, true
}

func sleepWithContext(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func drainAndClose(rc io.ReadCloser) {
	if rc == nil {
		return
	}
	_, _ = io.Copy(io.Discard, rc)
	_ = rc.Close()
}

func newAPIError(status int, req *http.Request, res *http.Response, body []byte) error {
	// Sanitize auth headers so credentials are never exposed via error inspection.
	sanitized := req.Clone(req.Context())
	sanitized.Header.Del("X-Access-Key")
	sanitized.Header.Del("X-Access-User")
	sanitized.Header.Del("X-Auth-Key")
	sanitized.Header.Del("X-Auth-Email")

	var apiErr types.ApiErrorResponse
	if err := json.Unmarshal(body, &apiErr); err == nil && (apiErr.Error.Message != "" || apiErr.Status.Code != "" || apiErr.Status.Message != "") {
		return &types.APIError{
			StatusCode: status,
			Request:    sanitized,
			Response:   res,
			Body:       body,
			Meta:       apiErr.Meta,
			Status:     apiErr.Status,
			ErrorBody:  apiErr.Error,
		}
	}
	// fallback
	return &types.APIError{
		StatusCode: status,
		Request:    sanitized,
		Response:   res,
		Body:       body,
	}
}
