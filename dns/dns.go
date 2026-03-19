package dns

import (
	"context"
	"net/http"
	"net/url"
	"strconv"

	"github.com/trafficmind/go/internal/httpclient"
	"github.com/trafficmind/go/option"
	"github.com/trafficmind/go/types"
)

// Service provides DNS record API operations.
type Service struct {
	client *httpclient.Client
}

// New creates a Service that uses the provided shared HTTP client.
func New(c *httpclient.Client) *Service {
	return &Service{client: c}
}

// ListParams configures filtering and pagination for ListRecords.
type ListParams struct {
	Query    string
	Page     int
	PageSize int
}

// ListRecords lists DNS records in a domain.
func (s *Service) ListRecords(ctx context.Context, domainID string, p ListParams, opts ...option.RequestOption) (*types.DomainRecordListResponse, error) {
	q := url.Values{}
	if p.Query != "" {
		q.Set("query", p.Query)
	}
	if p.Page > 0 {
		q.Set("page", strconv.Itoa(p.Page))
	}
	if p.PageSize > 0 {
		q.Set("page_size", strconv.Itoa(p.PageSize))
	}

	req, err := s.client.NewRequest(ctx, http.MethodGet, "/public/v1/domains/"+url.PathEscape(domainID)+"/records", q, nil)
	if err != nil {
		return nil, err
	}

	var out types.DomainRecordListResponse
	if err := s.client.Do(req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Batch applies create/update/delete changes to DNS records.
func (s *Service) Batch(ctx context.Context, domainID string, body types.BatchDNSRequest, opts ...option.RequestOption) (*types.DomainRecordBatchResponse, error) {
	req, err := s.client.NewRequest(ctx, http.MethodPost, "/public/v1/domains/"+url.PathEscape(domainID)+"/records/batch", nil, body)
	if err != nil {
		return nil, err
	}
	var out types.DomainRecordBatchResponse
	if err = s.client.Do(req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListAllRecords retrieves all DNS records for the domain by traversing pages.
func (s *Service) ListAllRecords(ctx context.Context, domainID string, p ListParams, opts ...option.RequestOption) (*types.DomainRecordListAllResponse, error) {
	page := p.Page
	if page <= 0 {
		page = 1
	}
	pageSize := p.PageSize
	if pageSize <= 0 {
		pageSize = 50
	}

	out := &types.DomainRecordListAllResponse{
		Payload: types.DomainRecordListPayload{
			Items: make([]types.DomainDNSRecord, 0, pageSize),
		},
	}
	for {
		resp, err := s.ListRecords(ctx, domainID, ListParams{
			Query:    p.Query,
			Page:     page,
			PageSize: pageSize,
		}, opts...)
		if err != nil {
			return nil, err
		}

		out.Meta = resp.Meta
		out.Status = resp.Status
		out.Payload.Items = append(out.Payload.Items, resp.Payload.Items...)
		out.Payload.Pagination = resp.Payload.Pagination
		out.Payload.SearchQuery = resp.Payload.SearchQuery

		ri := resp.Payload.Pagination
		hasNext := ri.Page*ri.PageSize < ri.Total
		if !hasNext {
			return out, nil
		}
		page++
	}
}
