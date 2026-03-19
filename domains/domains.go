package domains

import (
	"context"
	"net/http"
	"net/url"
	"strconv"

	"github.com/trafficmind/go/internal/httpclient"
	"github.com/trafficmind/go/option"
	"github.com/trafficmind/go/types"
)

// Service provides domain-related API operations.
type Service struct {
	client *httpclient.Client
}

// New creates a Service that uses the provided shared HTTP client.
func New(c *httpclient.Client) *Service {
	return &Service{client: c}
}

// ListParams configures filters and pagination for List.
type ListParams struct {
	MatchMode types.DomainMatchMode
	Query     string
	Page      int
	PageSize  int
}

// List returns domains visible to the authenticated account.
//
// Request options can be used to override per-request behavior such as retries.
func (s *Service) List(ctx context.Context, p ListParams, opts ...option.RequestOption) (*types.DomainListResponse, error) {
	q := url.Values{}
	query := p.Query
	if query != "" {
		q.Set("query", query)
	}
	if p.MatchMode != "" {
		q.Set("match_mode", string(p.MatchMode))
	}
	if p.Page > 0 {
		q.Set("page", strconv.Itoa(p.Page))
	}
	pageSize := p.PageSize
	if pageSize > 0 {
		q.Set("page_size", strconv.Itoa(pageSize))
	}

	req, err := s.client.NewRequest(ctx, http.MethodGet, "/public/v1/domains", q, nil)
	if err != nil {
		return nil, err
	}
	var out types.DomainListResponse
	if err := s.client.Do(req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Create creates a new domain.
func (s *Service) Create(ctx context.Context, body types.CreateDomainRequest, opts ...option.RequestOption) (*types.DomainResponse, error) {
	req, err := s.client.NewRequest(ctx, http.MethodPost, "/public/v1/domains", nil, body)
	if err != nil {
		return nil, err
	}
	var out types.DomainResponse
	if err := s.client.Do(req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get returns a domain by its identifier.
func (s *Service) Get(ctx context.Context, domainID string, opts ...option.RequestOption) (*types.DomainResponse, error) {
	req, err := s.client.NewRequest(ctx, http.MethodGet, "/public/v1/domains/"+url.PathEscape(domainID), nil, nil)
	if err != nil {
		return nil, err
	}
	var out types.DomainResponse
	if err := s.client.Do(req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete removes a domain by its identifier.
func (s *Service) Delete(ctx context.Context, domainID string, opts ...option.RequestOption) (*types.DomainRemovalResponse, error) {
	req, err := s.client.NewRequest(ctx, http.MethodDelete, "/public/v1/domains/"+url.PathEscape(domainID), nil, nil)
	if err != nil {
		return nil, err
	}
	var out types.DomainRemovalResponse
	if err := s.client.Do(req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListAll retrieves all domains by traversing all available pages.
func (s *Service) ListAll(ctx context.Context, p ListParams, opts ...option.RequestOption) (*types.DomainListAllResponse, error) {
	page := p.Page
	if page <= 0 {
		page = 1
	}
	pageSize := p.PageSize
	if pageSize <= 0 {
		pageSize = 50
	}

	out := &types.DomainListAllResponse{
		Payload: types.DomainListPayload{
			Items: make([]types.ResponseDomainRecord, 0, pageSize),
		},
	}
	for {
		resp, err := s.List(ctx, ListParams{
			MatchMode: p.MatchMode,
			Query:     p.Query,
			Page:      page,
			PageSize:  pageSize,
		}, opts...)
		if err != nil {
			return nil, err
		}

		out.Meta = resp.Meta
		out.Status = resp.Status
		out.Payload.Items = append(out.Payload.Items, resp.Payload.Items...)
		out.Payload.Pagination = resp.Payload.Pagination

		ri := resp.Payload.Pagination
		hasNext := ri.Page*ri.PageSize < ri.Total
		if !hasNext {
			return out, nil
		}
		page++
	}
}
