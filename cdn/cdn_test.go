package cdn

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

func TestCDNListStorages(t *testing.T) {
	svc := newService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("method=%s", r.Method)
		}
		if r.URL.Path != "/public/v1/cdn/storage" {
			t.Fatalf("path=%s", r.URL.Path)
		}
		if got := r.URL.Query().Get("page"); got != "1" {
			t.Fatalf("page=%q", got)
		}
		if got := r.URL.Query().Get("page_size"); got != "20" {
			t.Fatalf("page_size=%q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"status":{"code":"OK","message":"ok"},"meta":{"request_id":"r1","timestamp":"2026-03-12T00:00:00Z"},"payload":{"items":[{"id":"s1","name":"store1","files_count":1,"bytes_total":10}],"pagination":{"page":1,"page_size":20,"items":1,"total":1}}}`)
	})

	out, err := svc.ListStorages(context.Background(), ListParams{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatalf("ListStorages: %v", err)
	}
	if len(out.Payload.Items) != 1 || out.Payload.Items[0].ID != "s1" {
		t.Fatalf("unexpected: %+v", out)
	}
	if out.Payload.Pagination.Page != 1 || out.Payload.Pagination.PageSize != 20 || out.Payload.Pagination.Total != 1 {
		t.Fatalf("unexpected pagination: %+v", out.Payload.Pagination)
	}
}

func TestCDNCreateStorage(t *testing.T) {
	svc := newService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method=%s", r.Method)
		}
		if r.URL.Path != "/public/v1/cdn/storage" {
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
		if got["name"] != "store1" {
			t.Fatalf("name=%v", got["name"])
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"status":{"code":"CREATED","message":"created"},"meta":{"request_id":"r1","timestamp":"2026-03-12T00:00:00Z"},"payload":{"storage":{"id":"s1","name":"store1"}}}`)
	})

	out, err := svc.CreateStorage(context.Background(),
		types.CreateCDNStorageRequest{Name: "store1"},
	)
	if err != nil {
		t.Fatalf("CreateStorage: %v", err)
	}
	if out.Payload.Storage.ID != "s1" {
		t.Fatalf("unexpected: %+v", out)
	}
}

func TestCDNDeleteStorage(t *testing.T) {
	svc := newService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Fatalf("method=%s", r.Method)
		}
		if r.URL.Path != "/public/v1/cdn/storage/s1" {
			t.Fatalf("path=%s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `{"status":{"code":"OK","message":"ok"},"meta":{"request_id":"r1","timestamp":"2026-03-12T00:00:00Z"},"payload":{"result":{"message":"deleted"}}}`)
	})

	out, err := svc.DeleteStorage(context.Background(), "s1")
	if err != nil {
		t.Fatalf("DeleteStorage: %v", err)
	}
	if out.Payload.Result.Message != "deleted" {
		t.Fatalf("unexpected: %+v", out)
	}
}

func TestCDNRefreshStorage(t *testing.T) {
	svc := newService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method=%s", r.Method)
		}
		if r.URL.Path != "/public/v1/cdn/storage/s1/refresh" {
			t.Fatalf("path=%s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `{"status":{"code":"OK","message":"ok"},"meta":{"request_id":"r1","timestamp":"2026-03-12T00:00:00Z"},"payload":{"sync":{"status":"queued"}}}`)
	})

	out, err := svc.RefreshStorage(context.Background(), "s1")
	if err != nil {
		t.Fatalf("RefreshStorage: %v", err)
	}
	if out.Payload.Sync.Status != "queued" {
		t.Fatalf("unexpected: %+v", out)
	}
}

func TestCDNGetStorageUser(t *testing.T) {
	svc := newService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("method=%s", r.Method)
		}
		if r.URL.Path != "/public/v1/cdn/storage/s1/user" {
			t.Fatalf("path=%s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"status":{"code":"OK","message":"ok"},"meta":{"request_id":"r1","timestamp":"2026-03-12T00:00:00Z"},"payload":{"user":{"username":"u1","password":"p","sftp_host":"h","sftp_port":22,"storage_id":"s1"}}}`)
	})

	out, err := svc.GetStorageUser(context.Background(), "s1")
	if err != nil {
		t.Fatalf("GetStorageUser: %v", err)
	}
	if out.Payload.User.Username != "u1" {
		t.Fatalf("unexpected: %+v", out)
	}
}

func TestCDNCreateUser(t *testing.T) {
	svc := newService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method=%s", r.Method)
		}
		if r.URL.Path != "/public/v1/cdn/user" {
			t.Fatalf("path=%s", r.URL.Path)
		}
		bodyBytes, _ := io.ReadAll(r.Body)
		var got map[string]any
		if err := json.Unmarshal(bodyBytes, &got); err != nil {
			t.Fatalf("invalid json: %v", err)
		}
		if got["storage_id"] != "s1" {
			t.Fatalf("storage_id=%v", got["storage_id"])
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"status":{"code":"CREATED","message":"created"},"meta":{"request_id":"r1","timestamp":"2026-03-12T00:00:00Z"},"payload":{"user":{"username":"u1","storage_id":"s1"}}}`)
	})

	out, err := svc.CreateUser(context.Background(), types.CreateCDNUserRequest{StorageID: "s1"})
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	if out.Payload.User.StorageID != "s1" {
		t.Fatalf("unexpected: %+v", out)
	}
}

func TestCDNRevokeUser(t *testing.T) {
	svc := newService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method=%s", r.Method)
		}
		if r.URL.Path != "/public/v1/cdn/user/u1/revoke" {
			t.Fatalf("path=%s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"status":{"code":"OK","message":"ok"},"meta":{"request_id":"r1","timestamp":"2026-03-12T00:00:00Z"},"payload":{"user":{"username":"u1","storage_id":"s1"}}}`)
	})

	out, err := svc.RevokeUser(context.Background(), "u1")
	if err != nil {
		t.Fatalf("RevokeUser: %v", err)
	}
	if out.Payload.User.Username != "u1" {
		t.Fatalf("unexpected: %+v", out)
	}
}
