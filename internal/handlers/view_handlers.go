package handlers

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/scharph/orda/internal/ports"
)

type ViewHandlers struct {
	viewService ports.IViewService
}

func NewViewHandlers(service ports.IViewService) *ViewHandlers {
	return &ViewHandlers{service}
}

var _ ports.IViewHandlers = (*ViewHandlers)(nil)

func (h *ViewHandlers) Create(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	req := ports.ViewRequest{}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid data"})
	}

	res, err := h.viewService.Create(c.Context(), tenantID, req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Failed to create view"})
	}

	return c.Status(fiber.StatusCreated).JSON(res)
}

func (h *ViewHandlers) ReadMany(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	res, err := h.viewService.ReadMany(c.Context(), tenantID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to get views"})
	}
	if res == nil {
		return c.Status(fiber.StatusOK).JSON([]string{})
	}
	return c.Status(fiber.StatusOK).JSON(res)
}

func (h *ViewHandlers) ReadOne(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	id := c.Params("id")
	res, err := h.viewService.ReadOne(c.Context(), tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to get view"})
	}
	if res == nil {
		return c.Status(fiber.StatusOK).JSON([]string{})
	}
	return c.Status(fiber.StatusOK).JSON(res)
}

func (h *ViewHandlers) Update(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	req := ports.ViewRequest{}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid data"})
	}
	id := c.Params("id")
	res, err := h.viewService.Update(c.Context(), tenantID, id, req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Failed to update view"})
	}
	return c.Status(fiber.StatusOK).JSON(res)
}

func (h *ViewHandlers) Delete(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	id := c.Params("id")
	err := h.viewService.Delete(c.Context(), tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Failed to delete view"})
	}
	return c.Status(fiber.StatusNoContent).JSON(fiber.Map{})
}

func (h *ViewHandlers) SetRoles(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	id := c.Params("id")
	roles := []string{}
	if err := c.BodyParser(&roles); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid data"})
	}
	err := h.viewService.SetRoles(c.Context(), tenantID, id, roles...)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Failed to add roles"})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Roles updated successfully"})
}

func (h *ViewHandlers) GetRoles(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	id := c.Params("id")
	roles, err := h.viewService.GetRoles(c.Context(), tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Failed to get roles"})
	}
	return c.Status(fiber.StatusOK).JSON(roles)
}

func (h *ViewHandlers) GetProducts(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	id := c.Params("id")
	products, err := h.viewService.GetProducts(c.Context(), tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Failed to get products"})
	}
	return c.Status(fiber.StatusOK).JSON(products)
}

func (h *ViewHandlers) RemoveRoles(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	id := c.Params("id")
	roles := []string{}
	if err := c.BodyParser(&roles); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid data"})
	}
	err := h.viewService.RemoveRoles(c.Context(), tenantID, id, roles...)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Failed to remove roles"})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{})
}

func (h *ViewHandlers) SetOrAddProducts(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	id := c.Params("id")
	overwrite := c.QueryBool("overwrite", false)
	req := []*ports.ViewProductRequest{}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid data"})
	}
	if overwrite {
		err := h.viewService.SetProducts(c.Context(), tenantID, id, req...)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Failed to set products"})
		}
	} else {
		err := h.viewService.AddProducts(c.Context(), tenantID, id, req...)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Failed to add products"})
		}
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": fmt.Sprintf("%d Products updated successfully", len(req)),
	})
}

func (h *ViewHandlers) RemoveProducts(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	id := c.Params("id")
	productIds := []string{}
	if err := c.BodyParser(&productIds); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid data"})
	}
	err := h.viewService.RemoveProducts(c.Context(), tenantID, id, productIds...)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Failed to remove products"})
	}
	return c.SendStatus(fiber.StatusNoContent)
}
