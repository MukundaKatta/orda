package ports

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/scharph/orda/internal/domain"
)

type InvitationRequest struct {
	RoleIDs   []string   `json:"role_ids" validate:"required"`
	MaxUses   int        `json:"max_uses"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

type InvitationResponse struct {
	ID        string         `json:"id"`
	Token     string         `json:"token"`
	Roles     []RoleResponse `json:"roles"`
	MaxUses   int            `json:"max_uses"`
	Uses      int            `json:"uses"`
	ExpiresAt *time.Time     `json:"expires_at,omitempty"`
	Active    bool           `json:"active"`
}

type InvitationInfoResponse struct {
	TenantName string         `json:"tenant_name"`
	Roles      []RoleResponse `json:"roles"`
}

type InvitationRegisterRequest struct {
	Username string `json:"username" validate:"required,min=3,max=50"`
	PIN      string `json:"pin" validate:"required,min=4,max=8"`
}

type IInvitationRepository interface {
	Create(ctx context.Context, invitation *domain.Invitation) (*domain.Invitation, error)
	Read(ctx context.Context, tenantID string) ([]*domain.Invitation, error)
	ReadByID(ctx context.Context, id string) (*domain.Invitation, error)
	ReadByToken(ctx context.Context, token string) (*domain.Invitation, error)
	Update(ctx context.Context, invitation *domain.Invitation) (*domain.Invitation, error)
	Delete(ctx context.Context, id string) error
}

type IInvitationService interface {
	Create(ctx context.Context, tenantID string, req InvitationRequest) (*InvitationResponse, error)
	GetAll(ctx context.Context, tenantID string) ([]*InvitationResponse, error)
	Delete(ctx context.Context, tenantID, id string) error
	GetInfo(ctx context.Context, token string) (*InvitationInfoResponse, error)
	Register(ctx context.Context, token string, req InvitationRegisterRequest) error
}

type IInvitationHandlers interface {
	Create(c *fiber.Ctx) error
	GetAll(c *fiber.Ctx) error
	Delete(c *fiber.Ctx) error
	GetInfo(c *fiber.Ctx) error
	Register(c *fiber.Ctx) error
}
