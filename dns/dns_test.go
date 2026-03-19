package dns

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/trafficmind/go/internal/httpclient"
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

func TestDNSListRecords(t *testing.T) {
	svc := newService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("method=%s", r.Method)
		}
		if r.URL.Path != "/public/v1/domains/d1/records" {
			t.Fatalf("path=%s", r.URL.Path)
		}
		if got := r.URL.Query().Get("query"); got != "all" {
			t.Fatalf("query=%q", got)
		}
		if got := r.URL.Query().Get("page"); got != "1" {
			t.Fatalf("page=%q", got)
		}
		if got := r.URL.Query().Get("page_size"); got != "20" {
			t.Fatalf("page_size=%q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"status":{"code":"OK","message":"ok"},"meta":{"request_id":"r1","timestamp":"2026-03-12T00:00:00Z"},"payload":{"items":[{"id":"r1","type":"A","name":"example.com","content":"1.2.3.4","ttl":3600,"proxied":false}],"pagination":{"page":1,"page_size":20,"items":1,"total":1},"search_query":"all"}}`)
	})

	resp, err := svc.ListRecords(context.Background(), "d1", ListParams{Query: "all", Page: 1, PageSize: 20})
	if err != nil {
		t.Fatalf("ListRecords: %v", err)
	}
	if len(resp.Payload.Items) != 1 || resp.Payload.Items[0].ID != "r1" {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

func TestDNSBatch_ProxiedFalseIncluded(t *testing.T) {
	falseVal := false

	svc := newService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method=%s", r.Method)
		}
		if r.URL.Path != "/public/v1/domains/d1/records/batch" {
			t.Fatalf("path=%s", r.URL.Path)
		}
		bodyBytes, _ := io.ReadAll(r.Body)
		var got map[string]any
		if err := json.Unmarshal(bodyBytes, &got); err != nil {
			t.Fatalf("invalid json: %v", err)
		}
		updates, _ := got["updates"].([]any)
		if len(updates) != 1 {
			t.Fatalf("updates=%v", got["updates"])
		}
		p0, _ := updates[0].(map[string]any)
		if p0["id"] != "r1" {
			t.Fatalf("id=%v", p0["id"])
		}
		// Ensure proxied=false is present in JSON (not omitted).
		if v, ok := p0["proxied"]; !ok {
			t.Fatalf("proxied missing")
		} else if vb, ok := v.(bool); !ok || vb != false {
			t.Fatalf("proxied=%v", v)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"status":{"code":"CREATED","message":"created"},"meta":{"request_id":"r1","timestamp":"2026-03-12T00:00:00Z"},"payload":{"batch":{"creates":[],"replaces":[],"updates":[],"deletes":[]}}}`)
	})

	_, err := svc.Batch(context.Background(), "d1", types.BatchDNSRequest{
		Updates: []types.BatchDNSUpdate{{ID: "r1", Proxied: &falseVal}},
	})
	if err != nil {
		t.Fatalf("Batch: %v", err)
	}
}

func TestDNSBatch(t *testing.T) {
	svc := newService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method=%s", r.Method)
		}
		if r.URL.Path != "/public/v1/domains/d1/records/batch" {
			t.Fatalf("path=%s", r.URL.Path)
		}
		if ct := r.Header.Get("Content-Type"); ct != "application/json" {
			t.Fatalf("content-type=%q", ct)
		}
		bodyBytes, _ := io.ReadAll(r.Body)
		if len(bodyBytes) == 0 {
			t.Fatalf("empty body")
		}
		var got map[string]any
		if err := json.Unmarshal(bodyBytes, &got); err != nil {
			t.Fatalf("invalid json: %v", err)
		}
		creates, _ := got["creates"].([]any)
		if len(creates) != 1 {
			t.Fatalf("creates=%v", got["creates"])
		}
		p0, _ := creates[0].(map[string]any)
		if p0["type"] != "A" || p0["name"] != "example.com" || p0["content"] != "1.2.3.4" {
			t.Fatalf("post=%v", p0)
		}
		if p0["ttl"] != float64(3600) {
			t.Fatalf("ttl=%v", p0["ttl"])
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"status":{"code":"CREATED","message":"created"},"meta":{"request_id":"r1","timestamp":"2026-03-12T00:00:00Z"},"payload":{"batch":{"creates":[{"id":"r1","type":"A","name":"example.com","content":"1.2.3.4","ttl":3600,"proxied":false}],"replaces":[],"updates":[],"deletes":[]}}}`)
	})

	resp, err := svc.Batch(context.Background(), "d1", types.BatchDNSRequest{
		Creates: []types.BatchDNSCreate{{Type: "A", Name: "example.com", Content: "1.2.3.4", TTL: 3600}},
	})
	if err != nil {
		t.Fatalf("Batch: %v", err)
	}
	if len(resp.Payload.Batch.Creates) != 1 {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

func TestDNSListAllRecords(t *testing.T) {
	var attempts int32
	svc := newService(t, func(w http.ResponseWriter, _ *http.Request) {
		n := atomic.AddInt32(&attempts, 1)
		w.Header().Set("Content-Type", "application/json")
		if n == 1 {
			_, _ = io.WriteString(w, `{"status":{"code":"OK","message":"ok"},"meta":{"request_id":"r1","timestamp":"2026-03-12T00:00:00Z"},"payload":{"items":[{"id":"r1","type":"A","name":"a.example.com","content":"1.1.1.1","ttl":300}],"pagination":{"page":1,"page_size":1,"items":1,"total":2}}}`)
			return
		}
		_, _ = io.WriteString(w, `{"status":{"code":"OK","message":"ok"},"meta":{"request_id":"r2","timestamp":"2026-03-12T00:00:00Z"},"payload":{"items":[{"id":"r2","type":"A","name":"b.example.com","content":"2.2.2.2","ttl":300}],"pagination":{"page":2,"page_size":1,"items":1,"total":2}}}`)
	})

	resp, err := svc.ListAllRecords(context.Background(), "d1", ListParams{PageSize: 1})
	if err != nil {
		t.Fatalf("ListAllRecords: %v", err)
	}
	if len(resp.Payload.Items) != 2 {
		t.Fatalf("len(resp.Payload.Items)=%d want 2", len(resp.Payload.Items))
	}
	if resp.Payload.Items[0].ID != "r1" || resp.Payload.Items[1].ID != "r2" {
		t.Fatalf("unexpected records: %+v", resp.Payload.Items)
	}
	if resp.Meta.RequestID != "r2" {
		t.Fatalf("request_id=%q want r2", resp.Meta.RequestID)
	}
	if resp.Status.Code != "OK" {
		t.Fatalf("status=%q want OK", resp.Status.Code)
	}
}
