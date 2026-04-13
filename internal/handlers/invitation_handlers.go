package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/scharph/orda/internal/ports"
)

type InvitationHandlers struct {
	service ports.IInvitationService
}

var _ ports.IInvitationHandlers = (*InvitationHandlers)(nil)

func NewInvitationHandlers(service ports.IInvitationService) *InvitationHandlers {
	return &InvitationHandlers{service: service}
}

func (h *InvitationHandlers) Create(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	var req ports.InvitationRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid data"})
	}

	res, err := h.service.Create(c.Context(), tenantID, req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(res)
}

func (h *InvitationHandlers) GetAll(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	res, err := h.service.GetAll(c.Context(), tenantID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to get invitations"})
	}
	return c.Status(fiber.StatusOK).JSON(res)
}

func (h *InvitationHandlers) Delete(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	id := c.Params("id")
	err := h.service.Delete(c.Context(), tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// GetInfo is a public endpoint (no auth required) - token from URL
func (h *InvitationHandlers) GetInfo(c *fiber.Ctx) error {
	token := c.Params("token")
	res, err := h.service.GetInfo(c.Context(), token)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusOK).JSON(res)
}

// Register is a public endpoint (no auth required) - token from URL
func (h *InvitationHandlers) Register(c *fiber.Ctx) error {
	token := c.Params("token")
	var req ports.InvitationRegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid data"})
	}

	err := h.service.Register(c.Context(), token, req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"message": "Registration successful"})
}
