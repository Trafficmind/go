package settings

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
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

func TestSettingsGet(t *testing.T) {
	svc := newService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("method=%s", r.Method)
		}
		if r.URL.Path != "/public/v1/domains/d1/settings/ssl" {
			t.Fatalf("path=%s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"status":{"code":"OK","message":"ok"},"meta":{"request_id":"r1","timestamp":"2026-03-12T00:00:00Z"},"payload":{"setting":{"id":"ssl","value":"full"}}}`)
	})

	resp, err := svc.Get(context.Background(), "d1", "ssl")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if resp.Payload.Setting.ID != "ssl" || resp.Payload.Setting.Value != "full" {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

func TestSettingsUpdate(t *testing.T) {
	svc := newService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch {
			t.Fatalf("method=%s", r.Method)
		}
		if r.URL.Path != "/public/v1/domains/d1/settings/ssl" {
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
		if got["value"] != "strict" {
			t.Fatalf("value=%v", got["value"])
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"status":{"code":"OK","message":"ok"},"meta":{"request_id":"r1","timestamp":"2026-03-12T00:00:00Z"},"payload":{"setting":{"id":"ssl","value":"strict"}}}`)
	})

	resp, err := svc.Update(context.Background(), "d1", "ssl", types.UpdateDomainSettingRequest{Value: "strict"})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if resp.Payload.Setting.Value != "strict" {
		t.Fatalf("unexpected: %+v", resp)
	}
}
