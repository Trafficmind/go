package types

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestCDNUserResponseMarshalJSONRedactsPassword(t *testing.T) {
	t.Parallel()

	v := CDNUserResponse{
		Username: "alice",
		Password: stringPtr("plain-secret"),
	}
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	s := string(b)
	if strings.Contains(s, "plain-secret") {
		t.Fatalf("password leaked in JSON: %s", s)
	}
	if !strings.Contains(s, "\"password\":\"[REDACTED]\"") {
		t.Fatalf("redacted password missing in JSON: %s", s)
	}
}

func TestCDNStorageResponseMarshalJSONRedactsNestedPassword(t *testing.T) {
	t.Parallel()

	v := CDNStorageResponse{
		ID: "storage-1",
		CDNUser: &CDNUserResponse{
			Username: "alice",
			Password: stringPtr("plain-secret"),
		},
	}
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	s := string(b)
	if strings.Contains(s, "plain-secret") {
		t.Fatalf("nested password leaked in JSON: %s", s)
	}
	if !strings.Contains(s, "\"password\":\"[REDACTED]\"") {
		t.Fatalf("nested redacted password missing in JSON: %s", s)
	}
}

func stringPtr(v string) *string {
	return &v
}
