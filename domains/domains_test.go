package domains

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/trafficmind/go/internal/httpclient"
	"github.com/trafficmind/go/option"
	"github.com/trafficmind/go/types"
)

func newService(t *testing.T, handler http.HandlerFunc) *Service {
	t.Helper()
	srv := httptest.NewTLSServer(handler)
	t.Cleanup(srv.Close)

	hc, err := httpclient.New(httpclient.Config{
		BaseURL:       srv.URL,
		APIEmail:      "user@example.com",
		APIKey:        "test-key",
		HTTP:          srv.Client(),
		HTTPClientSet: true,
	})
	if err != nil {
		t.Fatalf("new httpclient: %v", err)
	}
	return New(hc)
}

func TestDomainsList(t *testing.T) {
	svc := newService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("method=%s", r.Method)
		}
		if r.URL.Path != "/public/v1/domains" {
			t.Fatalf("path=%s", r.URL.Path)
		}
		if r.Header.Get("X-Access-User") == "" || r.Header.Get("X-Access-Key") == "" {
			t.Fatalf("missing auth headers")
		}
		if got := r.URL.Query().Get("query"); got != "example.com" {
			t.Fatalf("query=%q", got)
		}
		if got := r.URL.Query().Get("match_mode"); got != "contains" {
			t.Fatalf("match_mode=%q", got)
		}
		if got := r.URL.Query().Get("page"); got != "1" {
			t.Fatalf("page=%q", got)
		}
		if got := r.URL.Query().Get("page_size"); got != "20" {
			t.Fatalf("page_size=%q", got)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"status":{"code":"OK","message":"ok"},"meta":{"request_id":"r1","timestamp":"2026-03-12T00:00:00Z"},"payload":{"items":[{"id":"d1","name":"example.com","group_id":1,"assigned_nameservers":["ns1","ns2"],"original_nameservers":["ons1","ons2"],"account":{"id":"a1","name":"acc"}}],"pagination":{"page":1,"page_size":20,"items":1,"total":1}}}`)
	})

	resp, err := svc.List(context.Background(), ListParams{Query: "example.com", MatchMode: types.DomainMatchModeContains, Page: 1, PageSize: 20})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(resp.Payload.Items) != 1 || resp.Payload.Items[0].ID != "d1" {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

func TestDomainsCreate(t *testing.T) {
	svc := newService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method=%s", r.Method)
		}
		if r.URL.Path != "/public/v1/domains" {
			t.Fatalf("path=%s", r.URL.Path)
		}
		bodyBytes, _ := io.ReadAll(r.Body)
		if len(bodyBytes) == 0 {
			t.Fatalf("empty body")
		}
		var got map[string]any
		if err := json.Unmarshal(bodyBytes, &got); err != nil {
			t.Fatalf("invalid json: %v", err)
		}
		if got["name"] != "example.com" {
			t.Fatalf("name=%v", got["name"])
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"status":{"code":"CREATED","message":"created"},"meta":{"request_id":"r1","timestamp":"2026-03-12T00:00:00Z"},"payload":{"domain":{"id":"d1","name":"example.com"}}}`)
	})

	resp, err := svc.Create(context.Background(), types.CreateDomainRequest{Name: "example.com"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if resp.Payload.Domain.ID != "d1" {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

func TestDomainsGet(t *testing.T) {
	svc := newService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("method=%s", r.Method)
		}
		if r.URL.Path != "/public/v1/domains/d1" {
			t.Fatalf("path=%s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"status":{"code":"OK","message":"ok"},"meta":{"request_id":"r1","timestamp":"2026-03-12T00:00:00Z"},"payload":{"domain":{"id":"d1","name":"example.com"}}}`)
	})

	resp, err := svc.Get(context.Background(), "d1")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if resp.Payload.Domain.ID != "d1" {
		t.Fatalf("unexpected domain id: %s", resp.Payload.Domain.ID)
	}
}

func TestDomainsDelete(t *testing.T) {
	svc := newService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Fatalf("method=%s", r.Method)
		}
		if r.URL.Path != "/public/v1/domains/d1" {
			t.Fatalf("path=%s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"status":{"code":"OK","message":"ok"},"meta":{"request_id":"r1","timestamp":"2026-03-12T00:00:00Z"},"payload":{"domain":{"id":"d1"}}}`)
	})

	resp, err := svc.Delete(context.Background(), "d1")
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if resp.Payload.Domain.ID != "d1" {
		t.Fatalf("unexpected id: %s", resp.Payload.Domain.ID)
	}
}

func TestDomainsGetPerRequestMaxRetriesOverride(t *testing.T) {
	var attempts int32

	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("method=%s", r.Method)
		}
		if r.URL.Path != "/public/v1/domains/d1" {
			t.Fatalf("path=%s", r.URL.Path)
		}

		n := atomic.AddInt32(&attempts, 1)
		if n <= 2 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = io.WriteString(w, `{"errors":[{"message":"temporary"}]}`)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"status":{"code":"OK","message":"ok"},"meta":{"request_id":"r1","timestamp":"2026-03-12T00:00:00Z"},"payload":{"domain":{"id":"d1","name":"example.com"}}}`)
	}))
	t.Cleanup(srv.Close)

	hc, err := httpclient.New(httpclient.Config{
		BaseURL:       srv.URL,
		APIEmail:      "user@example.com",
		APIKey:        "test-key",
		HTTP:          srv.Client(),
		HTTPClientSet: true,
		MaxRetries:    0,
		MaxRetriesSet: true,
	})
	if err != nil {
		t.Fatalf("new httpclient: %v", err)
	}

	svc := New(hc)
	resp, err := svc.Get(context.Background(), "d1", option.WithMaxRetries(2))
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if resp.Payload.Domain.ID != "d1" {
		t.Fatalf("unexpected domain id: %s", resp.Payload.Domain.ID)
	}
	if got := atomic.LoadInt32(&attempts); got != 3 {
		t.Fatalf("attempts=%d want 3", got)
	}
}

func TestDomainsListAll(t *testing.T) {
	var attempts int32
	svc := newService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("method=%s", r.Method)
		}
		n := atomic.AddInt32(&attempts, 1)
		w.Header().Set("Content-Type", "application/json")
		if n == 1 {
			_, _ = io.WriteString(w, `{"status":{"code":"OK","message":"ok"},"meta":{"request_id":"r1","timestamp":"2026-03-12T00:00:00Z"},"payload":{"items":[{"id":"d1","name":"example-1.com"}],"pagination":{"page":1,"page_size":1,"items":1,"total":2}}}`)
			return
		}
		_, _ = io.WriteString(w, `{"status":{"code":"OK","message":"ok"},"meta":{"request_id":"r2","timestamp":"2026-03-12T00:00:00Z"},"payload":{"items":[{"id":"d2","name":"example-2.com"}],"pagination":{"page":2,"page_size":1,"items":1,"total":2}}}`)
	})

	resp, err := svc.ListAll(context.Background(), ListParams{PageSize: 1})
	if err != nil {
		t.Fatalf("ListAll: %v", err)
	}
	if len(resp.Payload.Items) != 2 {
		t.Fatalf("len(resp.Payload.Items)=%d want 2", len(resp.Payload.Items))
	}
	if resp.Payload.Items[0].ID != "d1" || resp.Payload.Items[1].ID != "d2" {
		t.Fatalf("unexpected domains: %+v", resp.Payload.Items)
	}
	if resp.Meta.RequestID != "r2" {
		t.Fatalf("request_id=%q want r2", resp.Meta.RequestID)
	}
	if resp.Status.Code != "OK" {
		t.Fatalf("status=%q want OK", resp.Status.Code)
	}
}
