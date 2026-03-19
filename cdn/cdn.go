package cdn

import (
	"context"
	"net/http"
	"net/url"
	"strconv"

	"github.com/trafficmind/go/internal/httpclient"
	"github.com/trafficmind/go/option"
	"github.com/trafficmind/go/types"
)

// Service provides CDN-related API operations.
type Service struct {
	client *httpclient.Client
}

// New creates a Service that uses the provided shared HTTP client.
func New(c *httpclient.Client) *Service {
	return &Service{client: c}
}

// ListParams configures pagination for ListStorages.
type ListParams struct {
	Page     int
	PageSize int
}

// ListStorages returns CDN storages available to the authenticated account.
func (s *Service) ListStorages(ctx context.Context, p ListParams, opts ...option.RequestOption) (*types.CDNStorageListResponse, error) {
	q := url.Values{}
	if p.Page > 0 {
		q.Set("page", strconv.Itoa(p.Page))
	}
	if p.PageSize > 0 {
		q.Set("page_size", strconv.Itoa(p.PageSize))
	}

	req, err := s.client.NewRequest(ctx, http.MethodGet, "/public/v1/cdn/storage", q, nil)
	if err != nil {
		return nil, err
	}
	var out types.CDNStorageListResponse
	if err := s.client.Do(req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateStorage creates a CDN storage resource.
func (s *Service) CreateStorage(ctx context.Context, body types.CreateCDNStorageRequest, opts ...option.RequestOption) (*types.CDNStorageEnvelopeResponse, error) {
	req, err := s.client.NewRequest(ctx, http.MethodPost, "/public/v1/cdn/storage", nil, body)
	if err != nil {
		return nil, err
	}
	var out types.CDNStorageEnvelopeResponse
	if err := s.client.Do(req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteStorage deletes a CDN storage by ID.
func (s *Service) DeleteStorage(ctx context.Context, storageID string, opts ...option.RequestOption) (*types.OperationResultResponse, error) {
	req, err := s.client.NewRequest(ctx, http.MethodDelete, "/public/v1/cdn/storage/"+url.PathEscape(storageID), nil, nil)
	if err != nil {
		return nil, err
	}
	var out types.OperationResultResponse
	if err := s.client.Do(req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// RefreshStorage refreshes a CDN storage by ID.
func (s *Service) RefreshStorage(ctx context.Context, storageID string, opts ...option.RequestOption) (*types.SyncStateResponse, error) {
	req, err := s.client.NewRequest(ctx, http.MethodPost, "/public/v1/cdn/storage/"+url.PathEscape(storageID)+"/refresh", nil, nil)
	if err != nil {
		return nil, err
	}
	var out types.SyncStateResponse
	if err := s.client.Do(req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetStorageUser returns the user associated with a CDN storage.
func (s *Service) GetStorageUser(ctx context.Context, storageID string, opts ...option.RequestOption) (*types.CDNUserEnvelopeResponse, error) {
	req, err := s.client.NewRequest(ctx, http.MethodGet, "/public/v1/cdn/storage/"+url.PathEscape(storageID)+"/user", nil, nil)
	if err != nil {
		return nil, err
	}
	var out types.CDNUserEnvelopeResponse
	if err := s.client.Do(req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateUser creates a CDN user.
func (s *Service) CreateUser(ctx context.Context, body types.CreateCDNUserRequest, opts ...option.RequestOption) (*types.CDNUserEnvelopeResponse, error) {
	req, err := s.client.NewRequest(ctx, http.MethodPost, "/public/v1/cdn/user", nil, body)
	if err != nil {
		return nil, err
	}
	var out types.CDNUserEnvelopeResponse
	if err := s.client.Do(req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// RevokeUser revokes a CDN user by username.
func (s *Service) RevokeUser(ctx context.Context, username string, opts ...option.RequestOption) (*types.CDNUserEnvelopeResponse, error) {
	req, err := s.client.NewRequest(ctx, http.MethodPost, "/public/v1/cdn/user/"+url.PathEscape(username)+"/revoke", nil, nil)
	if err != nil {
		return nil, err
	}
	var out types.CDNUserEnvelopeResponse
	if err := s.client.Do(req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}
