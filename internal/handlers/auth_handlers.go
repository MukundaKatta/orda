package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/session"
	"github.com/scharph/orda/internal/accesscontrol"
	"github.com/scharph/orda/internal/ports"
	"github.com/scharph/orda/internal/util"
)

type AuthHandlers struct {
	userService   ports.IUserService
	sessionStore  session.Store
	psyncInstance *accesscontrol.PolicySync
}

func NewAuthHandlers(userService ports.IUserService, sessionStore session.Store, psyncInstance *accesscontrol.PolicySync) *AuthHandlers {
	return &AuthHandlers{userService, sessionStore, psyncInstance}
}

var _ ports.IAuthHandlers = (*AuthHandlers)(nil)

// Login
func (h *AuthHandlers) Login(c *fiber.Ctx) error {
	var req ports.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request",
		})
	}

	user, err := h.userService.GetUserByUsername(c.Context(), req.Username)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid credentials",
		})
	}

	if !util.VerifyPassword(req.Password, user.Password) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid credentials",
		})
	}

	sess, err := h.sessionStore.Get(c)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Session error",
		})
	}

	// Regenerate session ID to prevent session fixation
	if err := sess.Regenerate(); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to regenerate session",
		})
	}

	sess.Set("userid", user.Id)
	sess.Set("username", user.Username)
	sess.Set("roleid", user.RoleId)
	sess.Set("role", user.Role)

	sess.Save()

	return c.JSON(fiber.Map{
		"message": "Logged in successfully",
		"data":    user,
	})
}

func (h *AuthHandlers) Session(c *fiber.Ctx) error {
	sess := c.Locals("session")
	if sess == nil {
		return c.SendStatus(fiber.StatusNoContent)
	}

	// Type assert to session.Session
	sessObj, ok := sess.(*session.Session)
	if !ok {
		return c.SendStatus(fiber.StatusNoContent)
	}

	userID := sessObj.Get("userid")
	if userID == nil {
		return c.SendStatus(fiber.StatusUnauthorized)
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"username": sessObj.Get("username"),
		"role":     sessObj.Get("role"),
		"roleid":   sessObj.Get("roleid"),
	})
}

func (h *AuthHandlers) Logout(c *fiber.Ctx) error {
	sess := c.Locals("session")
	if sess == nil {
		return c.SendStatus(fiber.StatusNoContent)
	}

	// Type assert to session.Session
	sessObj, ok := sess.(*session.Session)
	if !ok {
		return c.SendStatus(fiber.StatusNoContent)
	}

	if err := sessObj.Destroy(); err != nil {
		return c.SendStatus(fiber.StatusInternalServerError)
	}

	c.ClearCookie("session_id")
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *AuthHandlers) RequireAuth(c *fiber.Ctx) error {
	// Use pre-loaded session from middleware instead of reloading from storage
	sess := c.Locals("session")
	if sess == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}

	// Type assert to session.Session
	sessObj, ok := sess.(*session.Session)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}

	userID := sessObj.Get("userid")
	if userID == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}

	// Cache auth data in locals for use in middleware chain
	c.Locals("userid", userID)
	c.Locals("username", sessObj.Get("username"))
	c.Locals("role", sessObj.Get("role"))
	c.Locals("roleid", sessObj.Get("roleid"))
	return c.Next()
}

func (h *AuthHandlers) RequireRole(role string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Get user role from session (cached from RequireAuth)
		userRole := c.Locals("role")
		if userRole == nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Unauthorized",
			})
		}

		userRoleStr, ok := userRole.(string)
		if !ok {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Unauthorized",
			})
		}

		// Check if user has required role (no database query needed)
		if userRoleStr != role {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "Insufficient permissions",
			})
		}

		return c.Next()
	}
}

func (h *AuthHandlers) Policy(c *fiber.Ctx) error {
	return c.JSON(h.psyncInstance.GetPolicies())
}

func (h *AuthHandlers) SetupStatus(c *fiber.Ctx) error {
	needsSetup, err := h.userService.NeedsSetup(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to check setup status",
		})
	}
	return c.JSON(fiber.Map{
		"required": needsSetup,
	})
}

func (h *AuthHandlers) Setup(c *fiber.Ctx) error {
	needsSetup, err := h.userService.NeedsSetup(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to check setup status",
		})
	}
	if !needsSetup {
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{
			"error": "Setup already completed",
		})
	}

	var req ports.SetupRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request",
		})
	}

	if req.Username == "" || req.Password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Username and password are required",
		})
	}

	user, err := h.userService.CreateAdmin(c.Context(), req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to complete setup",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Setup completed successfully",
		"data":    user,
	})
}
