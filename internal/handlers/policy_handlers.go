package handlers

import (
	"net/http"

	"github.com/gofiber/fiber/v2"
	"github.com/scharph/orda/internal/accesscontrol"
)

// PolicyHandler manages HTTP endpoints for policy management
type PolicyHandler struct {
	PolicySync *accesscontrol.PolicySync
}

// NewPolicyHandler creates a new PolicyHandler
func NewPolicyHandler(ps *accesscontrol.PolicySync) *PolicyHandler {
	return &PolicyHandler{PolicySync: ps}
}

// GetPolicies retrieves current policies for a tenant
func (ph *PolicyHandler) GetPolicies(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id")
	if tenantID == nil {
		return c.JSON(ph.PolicySync.GetPolicies())
	}
	return c.JSON(ph.PolicySync.GetTenantPolicies(tenantID.(string)))
}

func (ph *PolicyHandler) GetSubjects(c *fiber.Ctx) error {
	s, err := ph.PolicySync.GetSubjects()
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to get subjects"})
	}
	return c.JSON(s)
}

func (ph *PolicyHandler) GetRolePolicy(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	role := c.Params("role")
	return c.JSON(ph.PolicySync.GetRolePolicyInTenant(role, tenantID))
}

// UpdatePolicies updates policies for a tenant
func (ph *PolicyHandler) UpdatePolicies(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	var newPolicies []accesscontrol.Policy
	if err := c.BodyParser(&newPolicies); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid policy data"})
	}

	if err := ph.PolicySync.UpdateTenantPolicies(tenantID, newPolicies); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update policies"})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"status": "policies updated"})

}
