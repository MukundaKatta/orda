package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/scharph/orda/internal/ports"
)

type OrdaHandlers struct {
	ordaService ports.IOrderService
}

func NewOrderHandlers(ordaService ports.IOrderService) *OrdaHandlers {
	return &OrdaHandlers{
		ordaService: ordaService,
	}
}

var _ ports.IOrderHandlers = (*OrdaHandlers)(nil)

func (h *OrdaHandlers) GetOrderViews(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	roleid := c.Locals("roleid")
	if roleid == nil {
		return c.SendStatus(fiber.StatusUnauthorized)
	}

	views, err := h.ordaService.GetOrderViewsForRole(c.Context(), tenantID, roleid.(string))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusOK).JSON(views)

}

func (h *OrdaHandlers) GetOrderProducts(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	products, err := h.ordaService.GetOrderProducts(c.Context(), tenantID, c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusOK).JSON(products)

}

func (h *OrdaHandlers) GetOrderViewProducts(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	products, err := h.ordaService.GetOrderViewProducts(c.Context(), tenantID, c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusOK).JSON(products)
}
