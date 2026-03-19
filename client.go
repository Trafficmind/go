package trafficmind

import (
	"errors"
	"net/http"
	"strings"

	"github.com/trafficmind/go/cdn"
	"github.com/trafficmind/go/dns"
	"github.com/trafficmind/go/domains"
	"github.com/trafficmind/go/internal/httpclient"
	"github.com/trafficmind/go/settings"
	"github.com/trafficmind/go/waf"
)

// Option configures a Client before it is constructed by New.
type Option func(*httpclient.Config)

// Hook allows observing request/response lifecycle events.
type Hook = httpclient.Hook

// WithBaseURL sets the absolute API base URL used for all requests.
//
// The URL is validated when New is called. Only HTTPS URLs are accepted;
// passing an HTTP URL will cause New to return an error to prevent credentials
// from being transmitted in plaintext.
func WithBaseURL(baseURL string) Option {
	return func(cfg *httpclient.Config) {
		cfg.BaseURL = baseURL
	}
}

// WithHTTPClient sets the http.Client used to execute requests.
//
// Passing nil causes New to return an error.
func WithHTTPClient(c *http.Client) Option {
	return func(cfg *httpclient.Config) {
		cfg.HTTP = c
		cfg.HTTPClientSet = true
	}
}

// WithUserAgent sets the User-Agent header sent with SDK requests.
//
// If ua is empty or whitespace-only, the SDK default User-Agent is used.
func WithUserAgent(ua string) Option {
	return func(cfg *httpclient.Config) {
		cfg.UserAgent = ua
	}
}

// WithMaxRetries sets the default maximum number of retries for retryable requests.
//
// The value must be non-negative. The default is 2. A value of 0 disables retries.
//
// Example:
//
//	client, err := trafficmind.New(apiKey, apiEmail, trafficmind.WithMaxRetries(5))
func WithMaxRetries(n int) Option {
	return func(cfg *httpclient.Config) {
		cfg.MaxRetries = n
		cfg.MaxRetriesSet = true
	}
}

// WithHooks registers middleware hooks on the shared HTTP client.
func WithHooks(hooks ...Hook) Option {
	return func(cfg *httpclient.Config) {
		cfg.Hooks = append(cfg.Hooks, hooks...)
	}
}

// Client is the root SDK client that provides access to Trafficmind API services.
type Client struct {
	http *httpclient.Client

	Domains  *domains.Service
	DNS      *dns.Service
	WAF      *waf.Service
	Settings *settings.Service
	CDN      *cdn.Service
}

// New creates a Client configured with the provided credentials and options.
//
// apiKey and apiEmail are required and must be non-empty. Options can override
// the base URL, HTTP client, User-Agent, and retry behavior before the client is
// initialized. New returns a non-nil error if credentials are missing or any
// option produces an invalid client configuration.
func New(apiKey, apiEmail string, opts ...Option) (*Client, error) {
	apiKey = strings.TrimSpace(apiKey)
	if apiKey == "" {
		return nil, errors.New("api key is required")
	}
	apiEmail = strings.TrimSpace(apiEmail)
	if apiEmail == "" {
		return nil, errors.New("api email is required")
	}

	cfg := httpclient.Config{
		APIEmail: apiEmail,
		APIKey:   apiKey,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	hc, err := httpclient.New(cfg)
	if err != nil {
		return nil, err
	}

	c := &Client{http: hc}
	c.Domains = domains.New(hc)
	c.DNS = dns.New(hc)
	c.WAF = waf.New(hc)
	c.Settings = settings.New(hc)
	c.CDN = cdn.New(hc)
	return c, nil
}
