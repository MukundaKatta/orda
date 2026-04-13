package tenant

import (
	"context"
	"fmt"

	"github.com/scharph/orda/internal/domain"
	"github.com/scharph/orda/internal/ports"
	"gorm.io/gorm"
)

type TenantRepo struct {
	db *gorm.DB
}

var _ ports.ITenantRepository = (*TenantRepo)(nil)

func NewTenantRepo(db *gorm.DB) ports.ITenantRepository {
	return &TenantRepo{db}
}

func (r *TenantRepo) Create(ctx context.Context, tenant *domain.Tenant) (*domain.Tenant, error) {
	if err := r.db.WithContext(ctx).Create(tenant).Error; err != nil {
		return nil, fmt.Errorf("failed to create tenant: %w", err)
	}
	return tenant, nil
}

func (r *TenantRepo) Read(ctx context.Context) ([]*domain.Tenant, error) {
	var tenants []*domain.Tenant
	if err := r.db.WithContext(ctx).Find(&tenants).Error; err != nil {
		return nil, fmt.Errorf("failed to read tenants: %w", err)
	}
	return tenants, nil
}

func (r *TenantRepo) ReadByID(ctx context.Context, id string) (*domain.Tenant, error) {
	var tenant domain.Tenant
	if err := r.db.WithContext(ctx).First(&tenant, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("failed to read tenant by id: %w", err)
	}
	return &tenant, nil
}

func (r *TenantRepo) ReadByEmail(ctx context.Context, email string) (*domain.Tenant, error) {
	var tenant domain.Tenant
	if err := r.db.WithContext(ctx).First(&tenant, "email = ?", email).Error; err != nil {
		return nil, fmt.Errorf("failed to read tenant by email: %w", err)
	}
	return &tenant, nil
}

func (r *TenantRepo) ReadBySlug(ctx context.Context, slug string) (*domain.Tenant, error) {
	var tenant domain.Tenant
	if err := r.db.WithContext(ctx).First(&tenant, "slug = ?", slug).Error; err != nil {
		return nil, fmt.Errorf("failed to read tenant by slug: %w", err)
	}
	return &tenant, nil
}

func (r *TenantRepo) Update(ctx context.Context, id string, tenant *domain.Tenant) (*domain.Tenant, error) {
	var existing domain.Tenant
	if err := r.db.WithContext(ctx).First(&existing, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("failed to find tenant for update: %w", err)
	}

	tenant.ID = id
	if err := r.db.WithContext(ctx).Model(&existing).Updates(tenant).Error; err != nil {
		return nil, fmt.Errorf("failed to update tenant: %w", err)
	}

	// Reload the updated tenant
	if err := r.db.WithContext(ctx).First(&existing, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("failed to reload updated tenant: %w", err)
	}
	return &existing, nil
}

func (r *TenantRepo) Delete(ctx context.Context, id string) error {
	if err := r.db.WithContext(ctx).Delete(&domain.Tenant{}, "id = ?", id).Error; err != nil {
		return fmt.Errorf("failed to delete tenant: %w", err)
	}
	return nil
}
