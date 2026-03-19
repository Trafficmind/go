// Package option provides per-request SDK options.
package option

import (
	"fmt"
	"strings"
	"time"
)

type requestOptions struct {
	maxRetries     *int
	timeout        *time.Duration
	idempotencyKey *string
}

type requestOptionFunc func(*requestOptions) error

func (f requestOptionFunc) apply(opts *requestOptions) error {
	return f(opts)
}

// RequestOption configures a single SDK request without affecting client defaults.
type RequestOption interface {
	apply(*requestOptions) error
}

// ResolvedRequestOptions contains normalized request options after validation.
type ResolvedRequestOptions struct {
	MaxRetries     *int
	Timeout        *time.Duration
	IdempotencyKey *string
}

// ResolveRequestOptions validates and resolves request options for internal use.
func ResolveRequestOptions(opts ...RequestOption) (ResolvedRequestOptions, error) {
	var cfg requestOptions
	for _, opt := range opts {
		if opt == nil {
			continue
		}
		if err := opt.apply(&cfg); err != nil {
			return ResolvedRequestOptions{}, err
		}
	}
	return ResolvedRequestOptions{
		MaxRetries:     cfg.maxRetries,
		Timeout:        cfg.timeout,
		IdempotencyKey: cfg.idempotencyKey,
	}, nil
}

// WithMaxRetries overrides the maximum number of retry attempts for a single request.
//
// The value must be non-negative. A value of 0 disables retries for that request.
//
// Example:
//
//	domain, err := client.Domains.Get(ctx, domainID, option.WithMaxRetries(5))
func WithMaxRetries(n int) RequestOption {
	return requestOptionFunc(func(opts *requestOptions) error {
		if n < 0 {
			return fmt.Errorf("max retries must be >= 0")
		}
		v := n
		opts.maxRetries = &v
		return nil
	})
}

// WithTimeout overrides the timeout for a single request.
//
// The duration must be greater than zero.
func WithTimeout(d time.Duration) RequestOption {
	return requestOptionFunc(func(opts *requestOptions) error {
		if d <= 0 {
			return fmt.Errorf("timeout must be > 0")
		}
		v := d
		opts.timeout = &v
		return nil
	})
}

// WithIdempotencyKey sets Idempotency-Key for a single request.
//
// This option is intended for POST/DELETE operations.
func WithIdempotencyKey(key string) RequestOption {
	return requestOptionFunc(func(opts *requestOptions) error {
		k := strings.TrimSpace(key)
		if k == "" {
			return fmt.Errorf("idempotency key is required")
		}
		opts.idempotencyKey = &k
		return nil
	})
}
