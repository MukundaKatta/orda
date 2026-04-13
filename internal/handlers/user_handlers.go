package handlers

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/scharph/orda/internal/ports"
)

type UserHandlers struct {
	service ports.IUserService
}

var _ ports.IUserHandlers = (*UserHandlers)(nil)

func NewUserHandlers(service ports.IUserService) *UserHandlers {
	return &UserHandlers{service}
}

func (h *UserHandlers) GetAll(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	res, err := h.service.GetAllUsers(c.Context(), tenantID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to get users"})
	}
	return c.Status(fiber.StatusOK).JSON(res)
}

func (h *UserHandlers) Register(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	req := ports.UserRequest{}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid user data"})
	}

	res, err := h.service.Create(c.Context(), tenantID, req)
	if err != nil {
		fmt.Printf("Failed to create user: %s\n", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": fmt.Sprintf("Failed to create user: %s", err)})
	}
	return c.Status(fiber.StatusCreated).JSON(res)
}

func (h *UserHandlers) GetOne(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	id := c.Params("id")
	res, err := h.service.GetUserById(c.Context(), tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Failed to get user"})
	}
	return c.Status(fiber.StatusOK).JSON(res)
}

func (h *UserHandlers) Update(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	req := ports.UserRequest{}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid user data"})
	}
	req.Id = c.Params("id")

	res, err := h.service.Update(c.Context(), tenantID, req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": fmt.Sprintf("Failed to update user: %s", err)})
	}
	return c.Status(fiber.StatusOK).JSON(res)
}

func (h *UserHandlers) Delete(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	id := c.Params("id")
	err := h.service.Delete(c.Context(), tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": fmt.Sprintf("Failed to delete user: %s", err)})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"status": "success", "message": "User deleted"})
}
