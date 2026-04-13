package ports

import (
	"context"

	"github.com/gofiber/fiber/v2"
	"github.com/scharph/orda/internal/domain"
)

type TenantRequest struct {
	Name     string `json:"name" validate:"required"`
	Slug     string `json:"slug" validate:"required"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password,omitempty" validate:"min=8"`
	Active   bool   `json:"active"`
}

type TenantResponse struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Slug   string `json:"slug"`
	Email  string `json:"email"`
	Active bool   `json:"active"`
}

type ITenantRepository interface {
	Create(ctx context.Context, tenant *domain.Tenant) (*domain.Tenant, error)
	Read(ctx context.Context) ([]*domain.Tenant, error)
	ReadByID(ctx context.Context, id string) (*domain.Tenant, error)
	ReadByEmail(ctx context.Context, email string) (*domain.Tenant, error)
	ReadBySlug(ctx context.Context, slug string) (*domain.Tenant, error)
	Update(ctx context.Context, id string, tenant *domain.Tenant) (*domain.Tenant, error)
	Delete(ctx context.Context, id string) error
}

type ITenantService interface {
	Create(ctx context.Context, req TenantRequest) (*TenantResponse, error)
	GetAll(ctx context.Context) ([]*TenantResponse, error)
	GetByID(ctx context.Context, id string) (*TenantResponse, error)
	GetByEmail(ctx context.Context, email string) (*TenantResponse, error)
	Update(ctx context.Context, id string, req TenantRequest) (*TenantResponse, error)
	Delete(ctx context.Context, id string) error
	ValidateCredentials(ctx context.Context, email, password string) (*TenantResponse, error)
}

type ITenantHandlers interface {
	Create(c *fiber.Ctx) error
	GetAll(c *fiber.Ctx) error
	GetOne(c *fiber.Ctx) error
	Update(c *fiber.Ctx) error
	Delete(c *fiber.Ctx) error
}
