package types

import (
	"errors"
	"fmt"
	"net/http"
)

// APIError represents a non-2xx response from Trafficmind API.
type APIError struct {
	StatusCode int
	Request    *http.Request
	Response   *http.Response
	Body       []byte

	Meta      ResponseMeta
	Status    ApiErrorStatus
	ErrorBody ErrorBody
}

// Error returns a concise string representation of the API error.
//
// The message includes the HTTP status code and, when available, the first API
// error or message entry returned by the server.
func (e *APIError) Error() string {
	if e.ErrorBody.Message != "" {
		return fmt.Sprintf("trafficmind api error: status=%d code=%q message=%q", e.StatusCode, e.Status.Code, e.ErrorBody.Message)
	}
	if e.Status.Message != "" || e.Status.Code != "" {
		return fmt.Sprintf("trafficmind api error: status=%d code=%q message=%q", e.StatusCode, e.Status.Code, e.Status.Message)
	}
	return fmt.Sprintf("trafficmind api error: status=%d", e.StatusCode)
}

// Format implements fmt.Formatter to prevent Body from leaking potentially
// sensitive response content when the error is printed with %+v or %#v.
//
// Callers who need the raw body should access e.Body directly.
func (e *APIError) Format(f fmt.State, verb rune) {
	switch verb {
	case 'v':
		fmt.Fprintf(f, "APIError{StatusCode:%d, Body:[%d bytes redacted], Meta:%v, Status:%v, ErrorBody:%v}",
			e.StatusCode, len(e.Body), e.Meta, e.Status, e.ErrorBody)
	default:
		fmt.Fprint(f, e.Error())
	}
}

// IsAPIError reports whether err or any wrapped error is an APIError.
func IsAPIError(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr)
}

// AsAPIError finds and returns APIError from an error chain.
func AsAPIError(err error) (*APIError, bool) {
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		return nil, false
	}
	return apiErr, true
}
