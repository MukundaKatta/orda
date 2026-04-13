package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/scharph/orda/internal/ports"
)

type TenantHandlers struct {
	service ports.ITenantService
}

var _ ports.ITenantHandlers = (*TenantHandlers)(nil)

func NewTenantHandlers(service ports.ITenantService) *TenantHandlers {
	return &TenantHandlers{service: service}
}

func (h *TenantHandlers) Create(c *fiber.Ctx) error {
	var req ports.TenantRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid data"})
	}

	res, err := h.service.Create(c.Context(), req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(res)
}

func (h *TenantHandlers) GetAll(c *fiber.Ctx) error {
	res, err := h.service.GetAll(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to get tenants"})
	}
	return c.Status(fiber.StatusOK).JSON(res)
}

func (h *TenantHandlers) GetOne(c *fiber.Ctx) error {
	id := c.Params("id")
	res, err := h.service.GetByID(c.Context(), id)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant not found"})
	}
	return c.Status(fiber.StatusOK).JSON(res)
}

func (h *TenantHandlers) Update(c *fiber.Ctx) error {
	id := c.Params("id")
	var req ports.TenantRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid data"})
	}

	res, err := h.service.Update(c.Context(), id, req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusOK).JSON(res)
}

func (h *TenantHandlers) Delete(c *fiber.Ctx) error {
	id := c.Params("id")
	err := h.service.Delete(c.Context(), id)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.SendStatus(fiber.StatusNoContent)
}
