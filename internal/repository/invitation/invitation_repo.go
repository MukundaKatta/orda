package invitation

import (
	"context"
	"fmt"

	"github.com/scharph/orda/internal/database"
	"github.com/scharph/orda/internal/domain"
	"github.com/scharph/orda/internal/ports"
	"gorm.io/gorm"
)

type InvitationRepo struct {
	db *gorm.DB
}

var _ ports.IInvitationRepository = (*InvitationRepo)(nil)

func NewInvitationRepo(db *gorm.DB) ports.IInvitationRepository {
	return &InvitationRepo{db}
}

func (r *InvitationRepo) Create(ctx context.Context, invitation *domain.Invitation) (*domain.Invitation, error) {
	if err := r.db.WithContext(ctx).Create(invitation).Error; err != nil {
		return nil, fmt.Errorf("failed to create invitation: %w", err)
	}
	return invitation, nil
}

func (r *InvitationRepo) Read(ctx context.Context, tenantID string) ([]*domain.Invitation, error) {
	var invitations []*domain.Invitation
	if err := r.db.WithContext(ctx).Scopes(database.TenantScope(tenantID)).Preload("Roles").Find(&invitations).Error; err != nil {
		return nil, fmt.Errorf("failed to read invitations: %w", err)
	}
	return invitations, nil
}

func (r *InvitationRepo) ReadByID(ctx context.Context, id string) (*domain.Invitation, error) {
	var invitation domain.Invitation
	if err := r.db.WithContext(ctx).Preload("Roles").First(&invitation, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("failed to read invitation by id: %w", err)
	}
	return &invitation, nil
}

func (r *InvitationRepo) ReadByToken(ctx context.Context, token string) (*domain.Invitation, error) {
	var invitation domain.Invitation
	if err := r.db.WithContext(ctx).Preload("Roles").Preload("Tenant").First(&invitation, "token = ?", token).Error; err != nil {
		return nil, fmt.Errorf("failed to read invitation by token: %w", err)
	}
	return &invitation, nil
}

func (r *InvitationRepo) Update(ctx context.Context, invitation *domain.Invitation) (*domain.Invitation, error) {
	if err := r.db.WithContext(ctx).Save(invitation).Error; err != nil {
		return nil, fmt.Errorf("failed to update invitation: %w", err)
	}
	return invitation, nil
}

func (r *InvitationRepo) Delete(ctx context.Context, id string) error {
	if err := r.db.WithContext(ctx).Delete(&domain.Invitation{}, "id = ?", id).Error; err != nil {
		return fmt.Errorf("failed to delete invitation: %w", err)
	}
	return nil
}
