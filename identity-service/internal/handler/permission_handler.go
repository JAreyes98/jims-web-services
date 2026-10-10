package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"inventory/identity-service/internal/service"
)

type PermissionHandler struct {
	service service.PermissionService
}

func NewPermissionHandler(service service.PermissionService) *PermissionHandler {
	return &PermissionHandler{service: service}
}

func (h *PermissionHandler) CreateApplication(c *fiber.Ctx) error {
	var dto service.CreateApplicationDTO
	if err := c.BodyParser(&dto); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}

	if dto.Code == "" || dto.Name == "" {
		return fiber.NewError(fiber.StatusBadRequest, "code and name are required")
	}

	app, err := h.service.CreateApplication(dto)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	return c.Status(fiber.StatusCreated).JSON(app)
}

func (h *PermissionHandler) CreatePermission(c *fiber.Ctx) error {
	var dto service.CreatePermissionDTO
	if err := c.BodyParser(&dto); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}

	if dto.Code == "" || dto.ApplicationID.String() == "" {
		return fiber.NewError(fiber.StatusBadRequest, "code and application_id are required")
	}

	perm, err := h.service.CreatePermission(dto)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	return c.Status(fiber.StatusCreated).JSON(perm)
}

func (h *PermissionHandler) AssignAppsToTenant(c *fiber.Ctx) error {
	var dto service.AssignAppsToTenantDTO
	if err := c.BodyParser(&dto); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}

	if err := h.service.AssignAppsToTenant(dto); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	return c.JSON(fiber.Map{"message": "applications assigned to tenant successfully"})
}

func (h *PermissionHandler) AssignPermissionsToRole(c *fiber.Ctx) error {
	var dto service.AssignPermissionsToRoleDTO
	if err := c.BodyParser(&dto); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}

	if err := h.service.AssignPermissionsToRole(dto); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	return c.JSON(fiber.Map{"message": "permissions assigned to role successfully"})
}

func (h *PermissionHandler) ListApplications(c *fiber.Ctx) error {
	apps, err := h.service.ListApplications()
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(apps)
}

func (h *PermissionHandler) ListTenants(c *fiber.Ctx) error {
	tenants, err := h.service.ListTenants()
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(tenants)
}

func (h *PermissionHandler) UpdateTenantStatus(c *fiber.Ctx) error {
	tenantIDParam := c.Params("id")
	tenantID, err := uuid.Parse(tenantIDParam)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid tenant id format")
	}

	var payload struct {
		IsActive bool `json:"is_active"`
	}

	if err := c.BodyParser(&payload); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}

	if err := h.service.UpdateTenantStatus(tenantID, payload.IsActive); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(fiber.Map{
		"message": "tenant status updated successfully",
		"id":      tenantID,
		"active":  payload.IsActive,
	})
}

func (h *PermissionHandler) CreateRole(c *fiber.Ctx) error {
	var dto service.CreateRoleDTO
	if err := c.BodyParser(&dto); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}

	if dto.Name == "" {
		return fiber.NewError(fiber.StatusBadRequest, "role name is required")
	}

	role, err := h.service.CreateRole(dto)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	return c.Status(fiber.StatusCreated).JSON(role)
}

func (h *PermissionHandler) ListRoles(c *fiber.Ctx) error {
	roles, err := h.service.ListRoles()
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(roles)
}

func (h *PermissionHandler) GetRoleByID(c *fiber.Ctx) error {
	idParam, err := c.ParamsInt("id")
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid role id")
	}

	role, err := h.service.GetRoleByID(uint(idParam))
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "role not found")
	}

	return c.JSON(role)
}

func (h *PermissionHandler) UpdateRole(c *fiber.Ctx) error {
	idParam, err := c.ParamsInt("id")
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid role id")
	}

	var dto service.UpdateRoleDTO
	if err := c.BodyParser(&dto); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}

	role, err := h.service.UpdateRole(uint(idParam), dto)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	return c.JSON(role)
}
