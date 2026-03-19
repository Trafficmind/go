package waf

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

func TestWAFCreateAccountAccessRule(t *testing.T) {
	svc := newService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method=%s", r.Method)
		}
		if r.URL.Path != "/public/v1/accounts/a1/firewall_rules" {
			t.Fatalf("path=%s", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		if len(body) == 0 {
			t.Fatalf("empty body")
		}
		var got map[string]any
		if err := json.Unmarshal(body, &got); err != nil {
			t.Fatalf("invalid json: %v", err)
		}
		if got["mode"] != "block" {
			t.Fatalf("mode=%v", got["mode"])
		}
		cfg, _ := got["configuration"].(map[string]any)
		if cfg["target"] != "ip" || cfg["value"] != "1.2.3.4" {
			t.Fatalf("configuration=%v", got["configuration"])
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"status":{"code":"CREATED","message":"created"},"meta":{"request_id":"r1","timestamp":"2026-03-12T00:00:00Z"},"payload":{"acknowledged":true}}`)
	})

	out, err := svc.CreateAccountAccessRule(context.Background(), "a1", types.CreateAccountAccessRuleRequest{
		Mode: types.AccessRuleModeBlock,
		Configuration: types.CreateAccessRuleConfiguration{
			Target: types.AccessRuleTargetIP,
			Value:  "1.2.3.4",
		},
	})
	if err != nil {
		t.Fatalf("CreateAccountAccessRule: %v", err)
	}
	if !out.Payload.Acknowledged {
		t.Fatalf("unexpected: %+v", out)
	}
}

func TestWAFCreateDomainAccessRule(t *testing.T) {
	svc := newService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method=%s", r.Method)
		}
		if r.URL.Path != "/public/v1/domains/d1/firewall_rules" {
			t.Fatalf("path=%s", r.URL.Path)
		}
		bodyBytes, _ := io.ReadAll(r.Body)
		var got map[string]any
		if err := json.Unmarshal(bodyBytes, &got); err != nil {
			t.Fatalf("invalid json: %v", err)
		}
		if got["mode"] != "allow" {
			t.Fatalf("mode=%v", got["mode"])
		}
		cfg, _ := got["configuration"].(map[string]any)
		if cfg["target"] != "ip" || cfg["value"] != "1.2.3.4" {
			t.Fatalf("configuration=%v", got["configuration"])
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"status":{"code":"CREATED","message":"created"},"meta":{"request_id":"r1","timestamp":"2026-03-12T00:00:00Z"},"payload":{"acknowledged":true}}`)
	})

	out, err := svc.CreateDomainAccessRule(context.Background(), "d1", types.CreateDomainAccessRuleRequest{
		Mode: types.AccessRuleModeAllow,
		Configuration: types.CreateAccessRuleConfiguration{
			Target: types.AccessRuleTargetIP,
			Value:  "1.2.3.4",
		},
	})
	if err != nil {
		t.Fatalf("CreateDomainAccessRule: %v", err)
	}
	if !out.Payload.Acknowledged {
		t.Fatalf("unexpected: %+v", out)
	}
}
