package settings

import (
	"context"
	"net/http"
	"net/url"

	"github.com/trafficmind/go/internal/httpclient"
	"github.com/trafficmind/go/option"
	"github.com/trafficmind/go/types"
)

// Service provides domain settings API operations.
type Service struct {
	client *httpclient.Client
}

// New creates a Service that uses the provided shared HTTP client.
func New(c *httpclient.Client) *Service {
	return &Service{client: c}
}

// Get returns a domain setting by ID.
//
// Request options can be used to override per-request behavior such as retries.
func (s *Service) Get(ctx context.Context, domainID, settingID string, opts ...option.RequestOption) (*types.DomainSettingResponse, error) {
	req, err := s.client.NewRequest(ctx, http.MethodGet, "/public/v1/domains/"+url.PathEscape(domainID)+"/settings/"+url.PathEscape(settingID), nil, nil)
	if err != nil {
		return nil, err
	}
	var out types.DomainSettingResponse
	if err := s.client.Do(req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update updates a domain setting by ID.
//
// Request options can be used to override per-request behavior such as retries.
func (s *Service) Update(ctx context.Context, domainID, settingID string, body types.UpdateDomainSettingRequest, opts ...option.RequestOption) (*types.DomainSettingResponse, error) {
	req, err := s.client.NewRequest(ctx, http.MethodPatch, "/public/v1/domains/"+url.PathEscape(domainID)+"/settings/"+url.PathEscape(settingID), nil, body)
	if err != nil {
		return nil, err
	}
	var out types.DomainSettingResponse
	if err := s.client.Do(req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}
