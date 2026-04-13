package service

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/scharph/orda/internal/domain"
	"github.com/scharph/orda/internal/ports"
	"github.com/scharph/orda/internal/util"
)

type InvitationService struct {
	repo     ports.IInvitationRepository
	roleRepo ports.IRoleRepository
	userRepo ports.IUserRepository
}

var _ ports.IInvitationService = (*InvitationService)(nil)

func NewInvitationService(repo ports.IInvitationRepository, roleRepo ports.IRoleRepository, userRepo ports.IUserRepository) *InvitationService {
	return &InvitationService{repo: repo, roleRepo: roleRepo, userRepo: userRepo}
}

func (s *InvitationService) Create(ctx context.Context, tenantID string, req ports.InvitationRequest) (*ports.InvitationResponse, error) {
	if len(req.RoleIDs) == 0 {
		return nil, fmt.Errorf("at least one role is required")
	}

	// Generate secure random token
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}
	token := base64.URLEncoding.WithPadding(base64.NoPadding).EncodeToString(tokenBytes)

	// Verify roles exist
	var roles []domain.Role
	for _, roleID := range req.RoleIDs {
		role, err := s.roleRepo.ReadById(ctx, tenantID, roleID)
		if err != nil {
			return nil, fmt.Errorf("role %s not found: %w", roleID, err)
		}
		roles = append(roles, *role)
	}

	invitation := &domain.Invitation{
		TenantID: tenantID,
		Token:    token,
		Roles:    roles,
		MaxUses:  req.MaxUses,
		Active:   true,
	}

	if req.ExpiresAt != nil {
		invitation.ExpiresAt = sql.NullTime{Time: *req.ExpiresAt, Valid: true}
	}

	created, err := s.repo.Create(ctx, invitation)
	if err != nil {
		return nil, err
	}

	return toInvitationResponse(created), nil
}

func (s *InvitationService) GetAll(ctx context.Context, tenantID string) ([]*ports.InvitationResponse, error) {
	invitations, err := s.repo.Read(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	var res []*ports.InvitationResponse
	for _, inv := range invitations {
		res = append(res, toInvitationResponse(inv))
	}
	return res, nil
}

func (s *InvitationService) Delete(ctx context.Context, tenantID, id string) error {
	inv, err := s.repo.ReadByID(ctx, id)
	if err != nil {
		return err
	}
	if inv.TenantID != tenantID {
		return fmt.Errorf("invitation not found")
	}
	inv.Active = false
	_, err = s.repo.Update(ctx, inv)
	return err
}

func (s *InvitationService) GetInfo(ctx context.Context, token string) (*ports.InvitationInfoResponse, error) {
	inv, err := s.repo.ReadByToken(ctx, token)
	if err != nil {
		return nil, fmt.Errorf("invitation not found")
	}

	if !inv.Active {
		return nil, fmt.Errorf("invitation is no longer active")
	}

	if inv.ExpiresAt.Valid && inv.ExpiresAt.Time.Before(time.Now()) {
		return nil, fmt.Errorf("invitation has expired")
	}

	var roles []ports.RoleResponse
	for _, role := range inv.Roles {
		roles = append(roles, ports.RoleResponse{
			Id:   role.ID,
			Name: role.Name,
		})
	}

	return &ports.InvitationInfoResponse{
		TenantName: inv.Tenant.Name,
		Roles:      roles,
	}, nil
}

func (s *InvitationService) Register(ctx context.Context, token string, req ports.InvitationRegisterRequest) error {
	inv, err := s.repo.ReadByToken(ctx, token)
	if err != nil {
		return fmt.Errorf("invitation not found")
	}

	if !inv.Active {
		return fmt.Errorf("invitation is no longer active")
	}

	if inv.ExpiresAt.Valid && inv.ExpiresAt.Time.Before(time.Now()) {
		return fmt.Errorf("invitation has expired")
	}

	if inv.MaxUses > 0 && inv.Uses >= inv.MaxUses {
		return fmt.Errorf("invitation has reached maximum uses")
	}

	if len(inv.Roles) == 0 {
		return fmt.Errorf("invitation has no roles assigned")
	}

	// Hash the PIN
	hashedPIN, err := util.HashPassword(req.PIN)
	if err != nil {
		return fmt.Errorf("failed to hash PIN: %w", err)
	}

	// Create user in the invitation's tenant with the first role
	_, err = s.userRepo.Create(ctx, &domain.User{
		TenantID: inv.TenantID,
		Username: req.Username,
		PIN:      hashedPIN,
		RoleId:   inv.Roles[0].ID,
	})
	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}

	// Increment uses
	inv.Uses++
	if _, err := s.repo.Update(ctx, inv); err != nil {
		return fmt.Errorf("failed to update invitation: %w", err)
	}

	return nil
}

func toInvitationResponse(inv *domain.Invitation) *ports.InvitationResponse {
	var roles []ports.RoleResponse
	for _, role := range inv.Roles {
		roles = append(roles, ports.RoleResponse{
			Id:   role.ID,
			Name: role.Name,
		})
	}

	resp := &ports.InvitationResponse{
		ID:      inv.ID,
		Token:   inv.Token,
		Roles:   roles,
		MaxUses: inv.MaxUses,
		Uses:    inv.Uses,
		Active:  inv.Active,
	}

	if inv.ExpiresAt.Valid {
		resp.ExpiresAt = &inv.ExpiresAt.Time
	}

	return resp
}
