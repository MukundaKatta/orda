package service

import (
	"context"
	"fmt"

	"github.com/scharph/orda/internal/domain"
	"github.com/scharph/orda/internal/ports"
	"github.com/scharph/orda/internal/util"
)

type TenantService struct {
	repo ports.ITenantRepository
}

var _ ports.ITenantService = (*TenantService)(nil)

func NewTenantService(repo ports.ITenantRepository) *TenantService {
	return &TenantService{repo: repo}
}

func (s *TenantService) Create(ctx context.Context, req ports.TenantRequest) (*ports.TenantResponse, error) {
	if req.Name == "" || req.Slug == "" || req.Email == "" || req.Password == "" {
		return nil, fmt.Errorf("name, slug, email, and password are required")
	}

	hashed, err := util.HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	tenant, err := s.repo.Create(ctx, &domain.Tenant{
		Name:     req.Name,
		Slug:     req.Slug,
		Email:    req.Email,
		Password: hashed,
		Active:   true,
	})
	if err != nil {
		return nil, err
	}

	return toTenantResponse(tenant), nil
}

func (s *TenantService) GetAll(ctx context.Context) ([]*ports.TenantResponse, error) {
	tenants, err := s.repo.Read(ctx)
	if err != nil {
		return nil, err
	}

	var res []*ports.TenantResponse
	for _, t := range tenants {
		res = append(res, toTenantResponse(t))
	}
	return res, nil
}

func (s *TenantService) GetByID(ctx context.Context, id string) (*ports.TenantResponse, error) {
	tenant, err := s.repo.ReadByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return toTenantResponse(tenant), nil
}

func (s *TenantService) GetByEmail(ctx context.Context, email string) (*ports.TenantResponse, error) {
	tenant, err := s.repo.ReadByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	return toTenantResponse(tenant), nil
}

func (s *TenantService) Update(ctx context.Context, id string, req ports.TenantRequest) (*ports.TenantResponse, error) {
	update := &domain.Tenant{
		Name:   req.Name,
		Slug:   req.Slug,
		Email:  req.Email,
		Active: req.Active,
	}

	if req.Password != "" {
		hashed, err := util.HashPassword(req.Password)
		if err != nil {
			return nil, fmt.Errorf("failed to hash password: %w", err)
		}
		update.Password = hashed
	}

	tenant, err := s.repo.Update(ctx, id, update)
	if err != nil {
		return nil, err
	}
	return toTenantResponse(tenant), nil
}

func (s *TenantService) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

func (s *TenantService) ValidateCredentials(ctx context.Context, email, password string) (*ports.TenantResponse, error) {
	tenant, err := s.repo.ReadByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	if !tenant.Active {
		return nil, fmt.Errorf("tenant is inactive")
	}

	if !util.VerifyPassword(password, tenant.Password) {
		return nil, fmt.Errorf("invalid credentials")
	}

	return toTenantResponse(tenant), nil
}

func toTenantResponse(t *domain.Tenant) *ports.TenantResponse {
	return &ports.TenantResponse{
		ID:     t.ID,
		Name:   t.Name,
		Slug:   t.Slug,
		Email:  t.Email,
		Active: t.Active,
	}
}
