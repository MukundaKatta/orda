package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/session"
	"github.com/scharph/orda/internal/accesscontrol"
	"github.com/scharph/orda/internal/ports"
)

type AuthHandlers struct {
	userService   ports.IUserService
	tenantService ports.ITenantService
	sessionStore  session.Store
	psyncInstance *accesscontrol.PolicySync
}

func NewAuthHandlers(
	userService ports.IUserService,
	tenantService ports.ITenantService,
	sessionStore session.Store,
	psyncInstance *accesscontrol.PolicySync,
) *AuthHandlers {
	return &AuthHandlers{
		userService:   userService,
		tenantService: tenantService,
		sessionStore:  sessionStore,
		psyncInstance: psyncInstance,
	}
}

var _ ports.IAuthHandlers = (*AuthHandlers)(nil)

// TenantLogin authenticates a tenant via email + password
func (h *AuthHandlers) TenantLogin(c *fiber.Ctx) error {
	var req ports.TenantLoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request",
		})
	}

	if req.Email == "" || req.Password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Email and password are required",
		})
	}

	tenant, err := h.tenantService.ValidateCredentials(c.Context(), req.Email, req.Password)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Invalid credentials",
		})
	}

	sess, err := h.sessionStore.Get(c)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Session error",
		})
	}

	if err := sess.Regenerate(); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to regenerate session",
		})
	}

	sess.Set("tenant_id", tenant.ID)
	sess.Set("tenant_name", tenant.Name)
	sess.Set("tenant_slug", tenant.Slug)

	if err := sess.Save(); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to save session",
		})
	}

	return c.JSON(fiber.Map{
		"message": "Tenant logged in successfully",
		"data":    tenant,
	})
}

// UserLogin authenticates an internal user via PIN (requires active tenant session)
func (h *AuthHandlers) UserLogin(c *fiber.Ctx) error {
	var req ports.UserLoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request",
		})
	}

	if req.UserID == "" || req.PIN == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "User ID and PIN are required",
		})
	}

	sess, err := h.sessionStore.Get(c)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Session error",
		})
	}

	tenantID := sess.Get("tenant_id")
	if tenantID == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Tenant authentication required",
		})
	}

	tenantIDStr := tenantID.(string)

	user, err := h.userService.ValidatePIN(c.Context(), tenantIDStr, req.UserID, req.PIN)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Invalid credentials",
		})
	}

	sess.Set("userid", user.Id)
	sess.Set("username", user.Username)
	sess.Set("roleid", user.RoleId)
	sess.Set("role", user.Role)

	if err := sess.Save(); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to save session",
		})
	}

	return c.JSON(fiber.Map{
		"message": "User logged in successfully",
		"data":    user,
	})
}

// UserSwitch switches the active internal user (keeps tenant session)
func (h *AuthHandlers) UserSwitch(c *fiber.Ctx) error {
	// Same flow as UserLogin — just swaps user context while keeping tenant context
	return h.UserLogin(c)
}

// SystemLogin authenticates a super admin
func (h *AuthHandlers) SystemLogin(c *fiber.Ctx) error {
	var req ports.SystemLoginRequest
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

	// System admin uses a special "SYSTEM" tenant context
	user, err := h.userService.ValidatePassword(c.Context(), "SYSTEM", req.Username, req.Password)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Invalid credentials",
		})
	}

	sess, err := h.sessionStore.Get(c)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Session error",
		})
	}

	if err := sess.Regenerate(); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to regenerate session",
		})
	}

	sess.Set("tenant_id", "SYSTEM")
	sess.Set("tenant_name", "System")
	sess.Set("tenant_slug", "system")
	sess.Set("userid", user.Id)
	sess.Set("username", user.Username)
	sess.Set("roleid", user.RoleId)
	sess.Set("role", "superadmin")

	if err := sess.Save(); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to save session",
		})
	}

	return c.JSON(fiber.Map{
		"message": "System admin logged in successfully",
		"data": fiber.Map{
			"username": user.Username,
			"role":     "superadmin",
		},
	})
}

// Session returns current session info
func (h *AuthHandlers) Session(c *fiber.Ctx) error {
	sess := c.Locals("session")
	if sess == nil {
		return c.SendStatus(fiber.StatusNoContent)
	}

	sessObj, ok := sess.(*session.Session)
	if !ok {
		return c.SendStatus(fiber.StatusNoContent)
	}

	tenantID := sessObj.Get("tenant_id")
	if tenantID == nil {
		return c.SendStatus(fiber.StatusUnauthorized)
	}

	response := fiber.Map{
		"tenant_id":   sessObj.Get("tenant_id"),
		"tenant_name": sessObj.Get("tenant_name"),
		"tenant_slug": sessObj.Get("tenant_slug"),
	}

	// Include user info if user is logged in
	if userID := sessObj.Get("userid"); userID != nil {
		response["userid"] = userID
		response["username"] = sessObj.Get("username")
		response["role"] = sessObj.Get("role")
		response["roleid"] = sessObj.Get("roleid")
	}

	return c.Status(fiber.StatusOK).JSON(response)
}

// Logout destroys the session
func (h *AuthHandlers) Logout(c *fiber.Ctx) error {
	sess := c.Locals("session")
	if sess == nil {
		return c.SendStatus(fiber.StatusNoContent)
	}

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

// RequireTenantAuth middleware validates tenant_id in session
func (h *AuthHandlers) RequireTenantAuth(c *fiber.Ctx) error {
	sess := c.Locals("session")
	if sess == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}

	sessObj, ok := sess.(*session.Session)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}

	tenantID := sessObj.Get("tenant_id")
	if tenantID == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Tenant authentication required",
		})
	}

	c.Locals("tenant_id", tenantID)
	c.Locals("tenant_name", sessObj.Get("tenant_name"))
	c.Locals("tenant_slug", sessObj.Get("tenant_slug"))
	return c.Next()
}

// RequireUserAuth middleware validates both tenant and user in session
func (h *AuthHandlers) RequireUserAuth(c *fiber.Ctx) error {
	sess := c.Locals("session")
	if sess == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}

	sessObj, ok := sess.(*session.Session)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}

	tenantID := sessObj.Get("tenant_id")
	if tenantID == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Tenant authentication required",
		})
	}

	userID := sessObj.Get("userid")
	if userID == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "User authentication required",
		})
	}

	c.Locals("tenant_id", tenantID)
	c.Locals("tenant_name", sessObj.Get("tenant_name"))
	c.Locals("tenant_slug", sessObj.Get("tenant_slug"))
	c.Locals("userid", userID)
	c.Locals("username", sessObj.Get("username"))
	c.Locals("role", sessObj.Get("role"))
	c.Locals("roleid", sessObj.Get("roleid"))
	return c.Next()
}

// RequireSystemAuth middleware checks for superadmin role
func (h *AuthHandlers) RequireSystemAuth(c *fiber.Ctx) error {
	sess := c.Locals("session")
	if sess == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}

	sessObj, ok := sess.(*session.Session)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}

	role := sessObj.Get("role")
	if role == nil || role.(string) != "superadmin" {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "System admin access required",
		})
	}

	c.Locals("tenant_id", "SYSTEM")
	c.Locals("userid", sessObj.Get("userid"))
	c.Locals("username", sessObj.Get("username"))
	c.Locals("role", "superadmin")
	return c.Next()
}

// RequirePermission returns middleware that enforces Casbin permissions
func (h *AuthHandlers) RequirePermission(resource, action string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		role := c.Locals("role")
		if role == nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Unauthorized",
			})
		}

		tenantID := c.Locals("tenant_id")
		if tenantID == nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Unauthorized",
			})
		}

		roleStr := role.(string)
		tenantIDStr := tenantID.(string)

		// Superadmin bypasses tenant-level Casbin
		if roleStr == "superadmin" {
			return c.Next()
		}

		allowed, err := h.psyncInstance.Enforce(roleStr, tenantIDStr, resource, action)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Authorization error",
			})
		}

		if !allowed {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "Insufficient permissions",
			})
		}

		return c.Next()
	}
}

// Policy returns Casbin policies for the current tenant
func (h *AuthHandlers) Policy(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id")
	if tenantID == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}
	return c.JSON(h.psyncInstance.GetTenantPolicies(tenantID.(string)))
}
