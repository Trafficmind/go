package types

import (
	"errors"
	"fmt"
	"net/http"
	"testing"
)

func TestIsAPIErrorAndAsAPIError(t *testing.T) {
	t.Parallel()

	root := &APIError{
		StatusCode: http.StatusBadRequest,
		Status: ApiErrorStatus{
			Code:    "BAD_REQUEST",
			Message: "bad request",
		},
		ErrorBody: ErrorBody{Message: "bad request"},
	}
	err := fmt.Errorf("wrap: %w", root)

	if !IsAPIError(err) {
		t.Fatalf("IsAPIError should return true for wrapped APIError")
	}

	got, ok := AsAPIError(err)
	if !ok {
		t.Fatalf("AsAPIError should return true")
	}
	if got.StatusCode != http.StatusBadRequest {
		t.Fatalf("StatusCode=%d want %d", got.StatusCode, http.StatusBadRequest)
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("errors.As should find APIError")
	}
}

func TestIsAPIErrorFalseForOtherErrors(t *testing.T) {
	t.Parallel()

	err := errors.New("plain error")
	if IsAPIError(err) {
		t.Fatalf("IsAPIError should return false")
	}
	if got, ok := AsAPIError(err); ok || got != nil {
		t.Fatalf("AsAPIError should return nil,false for non APIError")
	}
}
