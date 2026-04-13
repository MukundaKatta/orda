package ports

import (
	"context"

	fiber "github.com/gofiber/fiber/v2"
	"github.com/scharph/orda/internal/domain"
)

type UserRequest struct {
	Id       string `json:"id"`
	Username string `json:"username"`
	Password string `json:"password,omitempty"`
	PIN      string `json:"pin,omitempty"`
	RoleId   string `json:"roleid"`
}

type UserResponse struct {
	Id       string `json:"id,omitempty"`
	Username string `json:"username"`
	Role     string `json:"role,omitempty"`
	RoleId   string `json:"roleid,omitempty"`
	Password string `json:"-"`
}

type IUserRepository interface {
	Create(ctx context.Context, user *domain.User) (*domain.User, error)
	Read(ctx context.Context, tenantID string) ([]domain.User, error)
	ReadById(ctx context.Context, tenantID, id string) (domain.User, error)
	ReadByUsername(ctx context.Context, tenantID, username string) (domain.User, error)
	Update(ctx context.Context, tenantID, id string, user *domain.User) (*domain.User, error)
	Delete(ctx context.Context, tenantID, id string) (bool, error)
}

type IUserService interface {
	GetAllUsers(ctx context.Context, tenantID string) ([]UserResponse, error)
	GetUserById(ctx context.Context, tenantID, id string) (*UserResponse, error)
	GetUserByUsername(ctx context.Context, tenantID, username string) (*UserResponse, error)
	GetTenantUsers(ctx context.Context, tenantID string) ([]UserResponse, error)
	Create(ctx context.Context, tenantID string, req UserRequest) (*UserResponse, error)
	Update(ctx context.Context, tenantID string, req UserRequest) (*UserResponse, error)
	Delete(ctx context.Context, tenantID, id string) error
	ValidatePIN(ctx context.Context, tenantID, userID, pin string) (*UserResponse, error)
	ValidatePassword(ctx context.Context, tenantID, username, password string) (*UserResponse, error)
}

type IUserHandlers interface {
	Register(c *fiber.Ctx) error
	GetAll(c *fiber.Ctx) error
	GetOne(c *fiber.Ctx) error
	Delete(c *fiber.Ctx) error
	Update(c *fiber.Ctx) error
}
