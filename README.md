# Trafficmind Go SDK

<a href="https://pkg.go.dev/github.com/trafficmind/go"><img src="https://pkg.go.dev/badge/github.com/trafficmind/go.svg" alt="Go Reference"></a>

Official Go SDK for the Trafficmind Public API (`/public/v1`): domains, DNS, settings, WAF, CDN.

### Design Principles

This SDK is designed to be:
- Idiomatic Go: context-aware, explicit error handling, no hidden globals.
- Safe by default: HTTPS enforced, retries only for read-only methods.
- Production-ready: concurrency-safe, timeout-aware, extensible via custom `http.Client`.
- Minimal but extensible: no built-in logging/tracing; bring your own observability stack.

The SDK does not start background goroutines and does not maintain internal global state.

> Default API endpoint: `https://api.trafficmind.com`  
> Requests are sent to: `/public/v1/...`

## Requirements

Go **1.22+**

## Installation

```go
import (
	trafficmind "github.com/trafficmind/go"
)
```

Install / upgrade:

```sh
go get github.com/trafficmind/go@latest
go mod tidy
```

Pin a version for production (recommended):

```sh
go get -u 'github.com/trafficmind/go@<tag-or-commit>'
go mod tidy
```

## Authentication

Trafficmind uses header-based auth:

- `X-Access-User` — account email
- `X-Access-Key` — API key

Authentication headers are injected per request. The SDK does not cache credentials globally.
For multi-account usage, create separate client instances.

## Quick Start

```go
ctx := context.Background()

client, err := trafficmind.New(apiKey, apiEmail)
if err != nil {
	log.Fatal(err)
}

domainsPage, err := client.Domains.List(ctx, domains.ListParams{
	Page:     1,
	PageSize: 20,
})
if err != nil {
	log.Fatal(err)
}

fmt.Println("domains:", len(domainsPage.Payload.Items))
```

## Usage

### Create a client

```go
package main

import (
	"context"
	"log"

	trafficmind "github.com/trafficmind/go"
)

func main() {
	client, err := trafficmind.New("YOUR_ACCESS_KEY", "YOUR_ACCESS_EMAIL")
	if err != nil {
		log.Fatal(err)
	}

	_ = client
	_ = context.Background()
}
```

### Staging / private deployments (Base URL)

```go
client, err := trafficmind.New(
	apiKey,
	apiEmail,
	trafficmind.WithBaseURL("https://staging.api.trafficmind.example"),
)
```

`WithBaseURL` must include scheme + host and must be HTTPS.

### Services

The root client exposes:

- `client.Domains` — domains
- `client.DNS` — DNS records
- `client.Settings` — domain settings
- `client.WAF` — access rules
- `client.CDN` — storages and CDN users

DTO/models are in `types/`.

### Examples

```go
package main

import (
	"context"
	"fmt"
	"log"

	trafficmind "github.com/trafficmind/go"
	"github.com/trafficmind/go/dns"
	"github.com/trafficmind/go/domains"
)

func main() {
	client, err := trafficmind.New("YOUR_ACCESS_KEY", "YOUR_ACCESS_EMAIL")
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	ds, err := client.Domains.List(ctx, domains.ListParams{Page: 1, PageSize: 20})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("domains:", len(ds.Payload.Items))
	if len(ds.Payload.Items) == 0 {
		return
	}

	domainID := ds.Payload.Items[0].ID

	recs, err := client.DNS.ListRecords(ctx, domainID, dns.ListParams{Query: "all", Page: 1, PageSize: 20})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("dns records:", len(recs.Payload.Items))
}
```

### Running the included example

`./examples/client` reads credentials from env vars:

- `TRAFFICMIND_AUTH_KEY`
- `TRAFFICMIND_AUTH_EMAIL`
- `TRAFFICMIND_BASE_URL` (optional)

```sh
TRAFFICMIND_AUTH_KEY=... TRAFFICMIND_AUTH_EMAIL=... go run ./examples/client
```

## Request options (functional options)

### Client options

- `trafficmind.WithBaseURL(...)`
- `trafficmind.WithHTTPClient(...)`
- `trafficmind.WithUserAgent(...)`
- `trafficmind.WithMaxRetries(...)`
- `trafficmind.WithHooks(...)`

```go
hc := &http.Client{Timeout: 10 * time.Second}

client, err := trafficmind.New(
	apiKey,
	apiEmail,
	trafficmind.WithHTTPClient(hc),
	trafficmind.WithUserAgent("my-service/1.2.3"),
	trafficmind.WithMaxRetries(5),
)
```

### Per-request options

The `option` package provides request-scoped overrides:

- `option.WithMaxRetries(...)`
- `option.WithTimeout(...)`
- `option.WithIdempotencyKey(...)` (for POST/DELETE)

```go
import "github.com/trafficmind/go/option"

list, err := client.Domains.List(
	ctx,
	domains.ListParams{Page: 1, PageSize: 20},
	option.WithMaxRetries(0),
	option.WithTimeout(3*time.Second),
)
_ = list
_ = err
```

## Pagination

List endpoints return pagination metadata in `payload.pagination`.

Helper iterators:
- `client.Domains.ListAll(...)`
- `client.DNS.ListAllRecords(...)`

```go
allDomains, err := client.Domains.ListAll(ctx, domains.ListParams{PageSize: 50})
if err == nil {
	fmt.Println("request id:", allDomains.Meta.RequestID)
	fmt.Println("domains:", len(allDomains.Payload.Items))
}
_ = err
```

## Errors

Non-2xx responses are returned as `*types.APIError`:

- `StatusCode` — HTTP status
- `Meta` — API response metadata (`request_id`, `timestamp`) when available
- `Status` — structured API status (`code`, `message`)
- `ErrorBody` — structured API error body (`type`, `message`, `details`)
- `Body` — raw response bytes
- `Request`, `Response` — underlying `*http.Request` / `*http.Response`

```go
import (
	"errors"
	"fmt"

	"github.com/trafficmind/go/types"
)

if err != nil {
	if types.IsAPIError(err) {
		apiErr, _ := types.AsAPIError(err)
		fmt.Println("status via helper:", apiErr.StatusCode)
	}

	var apiErr *types.APIError
	if errors.As(err, &apiErr) {
		fmt.Println("status:", apiErr.StatusCode)
		fmt.Println("request_id:", apiErr.Meta.RequestID)
		fmt.Println("code:", apiErr.Status.Code)
		fmt.Println("message:", apiErr.ErrorBody.Message)
	}
}
```

### Debugging HTTP requests safely

The SDK sanitizes auth headers (`X-Access-Key`, `X-Access-User`) on the request stored in `APIError`.

```go
import (
	"errors"
	"fmt"
	"net/http/httputil"

	"github.com/trafficmind/go/types"
)

if err != nil {
	var apiErr *types.APIError
	if errors.As(err, &apiErr) {
		if apiErr.Request != nil {
			b, _ := httputil.DumpRequestOut(apiErr.Request, true)
			fmt.Println(string(b))
		}
		fmt.Println("status:", apiErr.StatusCode)
		fmt.Println("body:", string(apiErr.Body))
	}
}
```

## Timeouts

If you don’t pass an HTTP client, the SDK uses `http.Client{Timeout: 30s}`.
You can also set timeout per request via `option.WithTimeout`.

## Retries & rate limits

Retries are limited to read-only methods (`GET`, `HEAD`, `OPTIONS`).

Defaults:
- max retries: **2**
- retryable status codes: `429`, `500`, `502`, `503`, `504`
- exponential backoff starting at 100ms, capped at 30s
- respects `Retry-After` for `429` / `503` when present

Writes are not retried automatically.

## Concurrency & Thread Safety

`trafficmind.Client` is safe for concurrent use by multiple goroutines.

## Observability

The SDK does not log by default. Use a custom `http.Client` / `Transport` for logging/tracing/metrics.

## Security

- Treat API keys as secrets.
- Avoid logging request/response headers and bodies in production.
- Use HTTPS endpoints only (`WithBaseURL` enforces this).

## Changelog

See [CHANGELOG.md](CHANGELOG.md) for release history and breaking changes.

## Testing

```sh
go test ./...
go test -race ./...
```

## License

Apache-2.0. See `LICENSE`.
