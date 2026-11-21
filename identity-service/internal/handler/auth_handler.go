package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"inventory/identity-service/internal/service"
)

type AuthHandler struct {
	authService service.AuthService
}

func NewAuthHandler(authService service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (h *AuthHandler) RegisterTenant(c *fiber.Ctx) error {
	var dto service.RegisterTenantDTO
	if err := c.BodyParser(&dto); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}

	if dto.TenantName == "" || dto.TenantSlug == "" || dto.Email == "" || dto.Password == "" {
		return fiber.NewError(fiber.StatusBadRequest, "missing required fields")
	}

	res, err := h.authService.RegisterTenant(dto)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	return c.Status(fiber.StatusCreated).JSON(res)
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var dto service.LoginDTO
	if err := c.BodyParser(&dto); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}

	if dto.TenantSlug == "" || dto.Email == "" || dto.Password == "" {
		return fiber.NewError(fiber.StatusBadRequest, "missing required fields")
	}

	res, err := h.authService.Login(dto)
	if err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, err.Error())
	}

	return c.JSON(res)
}

func (h *AuthHandler) CreateUser(c *fiber.Ctx) error {
	var dto service.CreateUserDTO
	if err := c.BodyParser(&dto); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}

	if dto.TenantID == uuid.Nil || dto.RoleID == 0 || dto.Email == "" || dto.Password == "" {
		return fiber.NewError(fiber.StatusBadRequest, "missing required fields")
	}

	user, err := h.authService.CreateUser(dto)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	return c.Status(fiber.StatusCreated).JSON(user)
}

func (h *AuthHandler) ListUsers(c *fiber.Ctx) error {
	tenantIDRaw := c.Locals("tenant_id")
	tenantID, ok := tenantIDRaw.(uuid.UUID)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "unauthorized access or missing tenant context")
	}

	users, err := h.authService.ListUsersByTenant(tenantID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(users)
}

func (h *AuthHandler) GetUserInfo(c *fiber.Ctx) error {

	userIDParam := c.Params("id")
	userID, err := uuid.Parse(userIDParam)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid user id")
	}

	user, err := h.authService.GetUserInfo(userID)
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "user not found")
	}

	return c.JSON(user)
}

func (h *AuthHandler) UpdateUserStatus(c *fiber.Ctx) error {
	tenantIDRaw := c.Locals("tenant_id")
	tenantID, ok := tenantIDRaw.(uuid.UUID)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "unauthorized access or missing tenant context")
	}

	userIDParam := c.Params("id")
	userID, err := uuid.Parse(userIDParam)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid user id format")
	}

	var payload struct {
		IsActive bool `json:"is_active"`
	}

	if err := c.BodyParser(&payload); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}

	dto := service.UpdateUserStatusDTO{
		UserID:   userID,
		TenantID: tenantID,
		IsActive: payload.IsActive,
	}

	if err := h.authService.UpdateUserStatus(dto); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(fiber.Map{
		"message": "user status updated successfully",
		"id":      userID,
		"active":  payload.IsActive,
	})
}

func (h *AuthHandler) UpdateUser(c *fiber.Ctx) error {
	tenantIDRaw := c.Locals("tenant_id")
	tenantID, ok := tenantIDRaw.(uuid.UUID)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "unauthorized access")
	}

	userIDParam := c.Params("id")
	userID, err := uuid.Parse(userIDParam)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid user id")
	}

	var dto service.UpdateUserDTO
	if err := c.BodyParser(&dto); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}

	dto.UserID = userID
	dto.TenantID = tenantID

	updatedUser, err := h.authService.UpdateUser(dto)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	return c.JSON(updatedUser)
}
