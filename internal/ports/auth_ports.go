package ports

import fiber "github.com/gofiber/fiber/v2"

type TenantLoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type UserLoginRequest struct {
	UserID string `json:"user_id" validate:"required"`
	PIN    string `json:"pin" validate:"required"`
}

type SystemLoginRequest struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required"`
}

type IAuthHandlers interface {
	// Tenant auth
	TenantLogin(c *fiber.Ctx) error
	// Internal user auth (PIN-based)
	UserLogin(c *fiber.Ctx) error
	UserSwitch(c *fiber.Ctx) error
	// System admin auth
	SystemLogin(c *fiber.Ctx) error

	Logout(c *fiber.Ctx) error
	Session(c *fiber.Ctx) error
	Policy(c *fiber.Ctx) error

	// Middleware
	RequireTenantAuth(c *fiber.Ctx) error
	RequireUserAuth(c *fiber.Ctx) error
	RequireSystemAuth(c *fiber.Ctx) error
	RequirePermission(resource, action string) fiber.Handler
}
