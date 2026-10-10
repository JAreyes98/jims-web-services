package handler

import (
	"net/http"
	"purchase-service/internal/domain"
	"purchase-service/internal/service"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type PurchaseHandler struct {
	service service.PurchaseService
}

func NewPurchaseHandler(s service.PurchaseService) *PurchaseHandler {
	return &PurchaseHandler{service: s}
}

// Helpers
func getTenantID(c *fiber.Ctx) (uuid.UUID, error) {
	if val := c.Get("X-Tenant-ID"); val != "" {
		return uuid.Parse(val)
	}

	if userToken, ok := c.Locals("user").(*jwt.Token); ok {
		if claims, ok := userToken.Claims.(jwt.MapClaims); ok {
			if tenantStr, ok := claims["tenant_id"].(string); ok {
				return uuid.Parse(tenantStr)
			}
		}
	}

	return uuid.Nil, fiber.NewError(http.StatusUnauthorized, "missing or invalid tenant_id")
}

func getUserID(c *fiber.Ctx) (uuid.UUID, error) {
	if val := c.Get("X-User-ID"); val != "" {
		return uuid.Parse(val)
	}

	if userToken, ok := c.Locals("user").(*jwt.Token); ok {
		if claims, ok := userToken.Claims.(jwt.MapClaims); ok {
			if userStr, ok := claims["user_id"].(string); ok {
				return uuid.Parse(userStr)
			} else if subStr, ok := claims["sub"].(string); ok {
				return uuid.Parse(subStr)
			}
		}
	}

	return uuid.Nil, fiber.NewError(http.StatusUnauthorized, "missing or invalid user_id")
}

// Supplier Handlers
func (h *PurchaseHandler) CreateSupplier(c *fiber.Ctx) error {
	tenantID, err := getTenantID(c)
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid tenant_id")
	}

	var sup domain.Supplier
	if err := c.BodyParser(&sup); err != nil {
		return fiber.NewError(http.StatusBadRequest, err.Error())
	}
	sup.TenantID = tenantID

	if err := h.service.CreateSupplier(c.Context(), &sup); err != nil {
		return fiber.NewError(http.StatusInternalServerError, err.Error())
	}
	return c.Status(http.StatusCreated).JSON(sup)
}

func (h *PurchaseHandler) ListSuppliers(c *fiber.Ctx) error {
	tenantID, err := getTenantID(c)
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid tenant_id")
	}
	list, err := h.service.ListSuppliers(c.Context(), tenantID)
	if err != nil {
		return fiber.NewError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(list)
}

func (h *PurchaseHandler) GetSupplierByID(c *fiber.Ctx) error {
	tenantID, err := getTenantID(c)
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid tenant_id")
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid id format")
	}

	sup, err := h.service.GetSupplierByID(c.Context(), tenantID, id)
	if err != nil {
		return fiber.NewError(http.StatusInternalServerError, err.Error())
	}
	if sup == nil {
		return fiber.NewError(http.StatusNotFound, "supplier not found")
	}
	return c.JSON(sup)
}

func (h *PurchaseHandler) UpdateSupplier(c *fiber.Ctx) error {
	tenantID, err := getTenantID(c)
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid tenant_id")
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid id format")
	}

	var sup domain.Supplier
	if err := c.BodyParser(&sup); err != nil {
		return fiber.NewError(http.StatusBadRequest, err.Error())
	}
	sup.ID = id
	sup.TenantID = tenantID

	if err := h.service.UpdateSupplier(c.Context(), &sup); err != nil {
		return fiber.NewError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(sup)
}

func (h *PurchaseHandler) DeleteSupplier(c *fiber.Ctx) error {
	tenantID, err := getTenantID(c)
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid tenant_id")
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid id format")
	}

	if err := h.service.DeleteSupplier(c.Context(), tenantID, id); err != nil {
		return fiber.NewError(http.StatusInternalServerError, err.Error())
	}
	return c.SendStatus(http.StatusNoContent)
}

// Purchase Order Handlers
func (h *PurchaseHandler) CreatePO(c *fiber.Ctx) error {
	tenantID, err := getTenantID(c)
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid tenant_id")
	}

	var po domain.PurchaseOrder
	if err := c.BodyParser(&po); err != nil {
		return fiber.NewError(http.StatusBadRequest, err.Error())
	}
	po.TenantID = tenantID

	if err := h.service.CreatePO(c.Context(), &po); err != nil {
		return fiber.NewError(http.StatusBadRequest, err.Error())
	}
	return c.Status(http.StatusCreated).JSON(po)
}

func (h *PurchaseHandler) ListPOs(c *fiber.Ctx) error {
	tenantID, err := getTenantID(c)
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid tenant_id")
	}
	status := c.Query("status")

	list, err := h.service.ListPOs(c.Context(), tenantID, status)
	if err != nil {
		return fiber.NewError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(list)
}

func (h *PurchaseHandler) GetPOByID(c *fiber.Ctx) error {
	tenantID, err := getTenantID(c)
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid tenant_id")
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid id format")
	}

	po, err := h.service.GetPOByID(c.Context(), tenantID, id)
	if err != nil {
		return fiber.NewError(http.StatusInternalServerError, err.Error())
	}
	if po == nil {
		return fiber.NewError(http.StatusNotFound, "purchase order not found")
	}
	return c.JSON(po)
}

func (h *PurchaseHandler) UpdatePO(c *fiber.Ctx) error {
	tenantID, err := getTenantID(c)
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid tenant_id")
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid id format")
	}

	var po domain.PurchaseOrder
	if err := c.BodyParser(&po); err != nil {
		return fiber.NewError(http.StatusBadRequest, err.Error())
	}
	po.ID = id
	po.TenantID = tenantID

	if err := h.service.UpdatePO(c.Context(), &po); err != nil {
		return fiber.NewError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(po)
}

func (h *PurchaseHandler) ApprovePO(c *fiber.Ctx) error {
	tenantID, err := getTenantID(c)
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid tenant_id")
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid id format")
	}

	if err := h.service.ApprovePO(c.Context(), tenantID, id); err != nil {
		return fiber.NewError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"status": "approved"})
}

func (h *PurchaseHandler) CancelPO(c *fiber.Ctx) error {
	tenantID, err := getTenantID(c)
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid tenant_id")
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid id format")
	}

	if err := h.service.CancelPO(c.Context(), tenantID, id); err != nil {
		return fiber.NewError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"status": "cancelled"})
}

func (h *PurchaseHandler) DeletePO(c *fiber.Ctx) error {
	tenantID, err := getTenantID(c)
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid tenant_id")
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid id format")
	}

	if err := h.service.DeletePO(c.Context(), tenantID, id); err != nil {
		return fiber.NewError(http.StatusBadRequest, err.Error())
	}
	return c.SendStatus(http.StatusNoContent)
}

// GoodsReceipt Handlers
func (h *PurchaseHandler) CreateGoodsReceipt(c *fiber.Ctx) error {
	tenantID, err := getTenantID(c)
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid tenant_id")
	}
	userID, _ := getUserID(c)

	var gr domain.GoodsReceipt
	if err := c.BodyParser(&gr); err != nil {
		return fiber.NewError(http.StatusBadRequest, err.Error())
	}
	gr.TenantID = tenantID
	gr.ReceivedBy = userID

	if err := h.service.CreateGoodsReceipt(c.Context(), &gr); err != nil {
		return fiber.NewError(http.StatusBadRequest, err.Error())
	}
	return c.Status(http.StatusCreated).JSON(gr)
}

func (h *PurchaseHandler) ListGoodsReceipts(c *fiber.Ctx) error {
	tenantID, err := getTenantID(c)
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid tenant_id")
	}

	var poIDPtr *uuid.UUID
	if poIDStr := c.Query("purchase_order_id"); poIDStr != "" {
		if parsed, err := uuid.Parse(poIDStr); err == nil {
			poIDPtr = &parsed
		}
	}

	list, err := h.service.ListGoodsReceipts(c.Context(), tenantID, poIDPtr)
	if err != nil {
		return fiber.NewError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(list)
}

func (h *PurchaseHandler) GetGoodsReceiptByID(c *fiber.Ctx) error {
	tenantID, err := getTenantID(c)
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid tenant_id")
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid id format")
	}

	gr, err := h.service.GetGoodsReceiptByID(c.Context(), tenantID, id)
	if err != nil {
		return fiber.NewError(http.StatusInternalServerError, err.Error())
	}
	if gr == nil {
		return fiber.NewError(http.StatusNotFound, "goods receipt not found")
	}
	return c.JSON(gr)
}
