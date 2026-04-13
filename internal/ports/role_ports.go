package ports

import (
	"context"

	"github.com/gofiber/fiber/v2"
	"github.com/scharph/orda/internal/domain"
)

type RoleRequest struct {
	Id   string `json:"id,omitempty"`
	Name string `json:"name"`
}

type RoleResponse struct {
	Id    string         `json:"id,omitempty"`
	Name  string         `json:"name"`
	Users []UserResponse `json:"users,omitempty"`
}

type IRoleRepository interface {
	Create(ctx context.Context, role *domain.Role) (*domain.Role, error)
	Read(ctx context.Context, tenantID string) ([]*domain.Role, error)
	ReadById(ctx context.Context, tenantID, id string) (*domain.Role, error)
	ReadByName(ctx context.Context, tenantID, name string) (*domain.Role, error)
	Delete(ctx context.Context, tenantID, id string) (bool, error)
	Update(ctx context.Context, tenantID, id string, role *domain.Role) (*domain.Role, error)
}

type IRoleService interface {
	Create(ctx context.Context, tenantID string, req RoleRequest) (*RoleResponse, error)
	GetAll(ctx context.Context, tenantID string) ([]RoleResponse, error)
	GetById(ctx context.Context, tenantID, id string) (*RoleResponse, error)
	GetByName(ctx context.Context, tenantID, name string) (*RoleResponse, error)
	Delete(ctx context.Context, tenantID, id string) (bool, error)
	Update(ctx context.Context, tenantID, id string, req RoleRequest) (*RoleResponse, error)
}

type IRoleHandlers interface {
	Create(c *fiber.Ctx) error
	GetAll(c *fiber.Ctx) error
	GetOne(c *fiber.Ctx) error
	Delete(c *fiber.Ctx) error
	Update(c *fiber.Ctx) error
}
