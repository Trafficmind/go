package types

import (
	"encoding/json"
	"fmt"
)

// String implements fmt.Stringer. Password is always redacted to prevent
// accidental exposure in logs, error messages, or debug output.
//
// Use the Password field directly only when you explicitly need the value.
func (r CDNUserResponse) String() string {
	password := "nil"
	if r.Password != nil {
		password = "[REDACTED]"
	}
	return fmt.Sprintf(
		"CDNUserResponse{Username:%q, Password:%s, SFTPHost:%q, SFTPPort:%d, StorageID:%q}",
		r.Username, password, r.SFTPHost, r.SFTPPort, r.StorageID,
	)
}

// GoString implements fmt.GoStringer (%#v). Password is always redacted.
func (r CDNUserResponse) GoString() string {
	password := "nil"
	if r.Password != nil {
		password = `"[REDACTED]"`
	}
	return fmt.Sprintf(
		`types.CDNUserResponse{Username:%q, Password:%s, SFTPHost:%q, SFTPPort:%d, StorageID:%q}`,
		r.Username, password, r.SFTPHost, r.SFTPPort, r.StorageID,
	)
}

// MarshalJSON redacts Password to prevent accidental leakage when response
// objects are re-serialized for logs, caching, or diagnostics.
func (r CDNUserResponse) MarshalJSON() ([]byte, error) {
	type alias CDNUserResponse
	out := alias(r)
	if out.Password != nil {
		redacted := "[REDACTED]"
		out.Password = &redacted
	}
	return json.Marshal(out)
}
