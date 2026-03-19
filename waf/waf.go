package waf

import (
	"context"
	"net/http"
	"net/url"

	"github.com/trafficmind/go/internal/httpclient"
	"github.com/trafficmind/go/option"
	"github.com/trafficmind/go/types"
)

// Service provides WAF access rule API operations.
type Service struct {
	client *httpclient.Client
}

// New creates a Service that uses the provided shared HTTP client.
func New(c *httpclient.Client) *Service {
	return &Service{client: c}
}

// CreateAccountAccessRule creates an account-scoped access rule.
// POST /public/v1/accounts/:accountID/firewall_rules
func (s *Service) CreateAccountAccessRule(ctx context.Context, accountID string, body types.CreateAccountAccessRuleRequest, opts ...option.RequestOption) (*types.ActionAckResponse, error) {
	req, err := s.client.NewRequest(ctx, http.MethodPost, "/public/v1/accounts/"+url.PathEscape(accountID)+"/firewall_rules", nil, body)
	if err != nil {
		return nil, err
	}
	var out types.ActionAckResponse
	if err := s.client.Do(req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateDomainAccessRule creates a domain-scoped access rule.
// POST /public/v1/domains/:domainID/firewall_rules
func (s *Service) CreateDomainAccessRule(ctx context.Context, domainID string, body types.CreateDomainAccessRuleRequest, opts ...option.RequestOption) (*types.ActionAckResponse, error) {
	req, err := s.client.NewRequest(ctx, http.MethodPost, "/public/v1/domains/"+url.PathEscape(domainID)+"/firewall_rules", nil, body)
	if err != nil {
		return nil, err
	}
	var out types.ActionAckResponse
	if err := s.client.Do(req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}
