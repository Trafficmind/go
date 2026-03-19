package httpclient

import "fmt"

// String redacts secrets to prevent accidental credential exposure in logs.
func (c Config) String() string {
	return fmt.Sprintf(
		"Config{BaseURL:%q, APIEmail:[REDACTED], APIKey:[REDACTED], UserAgent:%q, HTTP:%t, HTTPClientSet:%t, MaxRetries:%d, MaxRetriesSet:%t}",
		c.BaseURL, c.UserAgent, c.HTTP != nil, c.HTTPClientSet, c.MaxRetries, c.MaxRetriesSet,
	)
}

// GoString redacts secrets to prevent accidental credential exposure in %#v logs.
func (c Config) GoString() string {
	return fmt.Sprintf(
		`httpclient.Config{BaseURL:%q, APIEmail:"[REDACTED]", APIKey:"[REDACTED]", UserAgent:%q, HTTP:%t, HTTPClientSet:%t, MaxRetries:%d, MaxRetriesSet:%t}`,
		c.BaseURL, c.UserAgent, c.HTTP != nil, c.HTTPClientSet, c.MaxRetries, c.MaxRetriesSet,
	)
}

// String redacts secrets to prevent accidental credential exposure in logs.
func (c *Client) String() string {
	if c == nil {
		return "(*httpclient.Client)(nil)"
	}
	baseURL := ""
	if c.baseURL != nil {
		baseURL = c.baseURL.String()
	}
	return fmt.Sprintf(
		"Client{baseURL:%q, apiEmail:[REDACTED], apiKey:[REDACTED], userAgent:%q, http:%t, maxRetries:%d}",
		baseURL, c.userAgent, c.http != nil, c.maxRetries,
	)
}

// GoString redacts secrets to prevent accidental credential exposure in %#v logs.
func (c *Client) GoString() string {
	if c == nil {
		return "(*httpclient.Client)(nil)"
	}
	baseURL := ""
	if c.baseURL != nil {
		baseURL = c.baseURL.String()
	}
	return fmt.Sprintf(
		`&httpclient.Client{baseURL:%q, apiEmail:"[REDACTED]", apiKey:"[REDACTED]", userAgent:%q, http:%t, maxRetries:%d}`,
		baseURL, c.userAgent, c.http != nil, c.maxRetries,
	)
}
