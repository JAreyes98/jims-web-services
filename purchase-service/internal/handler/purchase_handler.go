package handler

import (
	"context"
	"errors"
	"net/http"
	"purchase-service/internal/domain"
	"purchase-service/internal/service"
	"strings"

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

func (h *PurchaseHandler) RegisterRoutes(router fiber.Router) {
	suppliers := router.Group("/suppliers")
	suppliers.Post("/", h.CreateSupplier)
	suppliers.Get("/", h.ListSuppliers)
	suppliers.Get("/:id", h.GetSupplierByID)
	suppliers.Put("/:id", h.UpdateSupplier)
	suppliers.Delete("/:id", h.DeleteSupplier)

	orders := router.Group("/purchase-orders")
	orders.Post("/", h.CreatePO)
	orders.Get("/", h.ListPOs)
	orders.Get("/:id", h.GetPOByID)
	orders.Put("/:id", h.UpdatePO)
	orders.Post("/:id/approve", h.ApprovePO)
	orders.Post("/:id/cancel", h.CancelPO)
	orders.Delete("/:id", h.DeletePO)

	receipts := router.Group("/goods-receipts")
	receipts.Post("/", h.CreateGoodsReceipt)
	receipts.Get("/", h.ListGoodsReceipts)
	receipts.Get("/:id", h.GetGoodsReceiptByID)
}

func getTenantID(c *fiber.Ctx) (uuid.UUID, error) {
	if claims, ok := c.Locals("claims").(*service.JWTClaims); ok && claims.TenantID != uuid.Nil {
		return claims.TenantID, nil
	}

	if userToken, ok := c.Locals("user").(*jwt.Token); ok {
		if claims, ok := userToken.Claims.(jwt.MapClaims); ok {
			if tenantStr, ok := claims["tenant_id"].(string); ok {
				parsed, err := uuid.Parse(tenantStr)
				if err == nil && parsed != uuid.Nil {
					return parsed, nil
				}
			}
		}
	}

	if val := c.Get("X-Tenant-ID"); val != "" {
		parsed, err := uuid.Parse(val)
		if err == nil && parsed != uuid.Nil {
			return parsed, nil
		}
	}

	return uuid.Nil, fiber.NewError(http.StatusUnauthorized, "missing or invalid tenant_id")
}

func getUserID(c *fiber.Ctx) (uuid.UUID, error) {
	if claims, ok := c.Locals("claims").(*service.JWTClaims); ok && claims.UserID != uuid.Nil {
		return claims.UserID, nil
	}

	if userToken, ok := c.Locals("user").(*jwt.Token); ok {
		if claims, ok := userToken.Claims.(jwt.MapClaims); ok {
			if userStr, ok := claims["user_id"].(string); ok {
				parsed, err := uuid.Parse(userStr)
				if err == nil && parsed != uuid.Nil {
					return parsed, nil
				}
			}
			if subStr, ok := claims["sub"].(string); ok {
				parsed, err := uuid.Parse(subStr)
				if err == nil && parsed != uuid.Nil {
					return parsed, nil
				}
			}
		}
	}

	if val := c.Get("X-User-ID"); val != "" {
		parsed, err := uuid.Parse(val)
		if err == nil && parsed != uuid.Nil {
			return parsed, nil
		}
	}

	return uuid.Nil, fiber.NewError(http.StatusUnauthorized, "missing or invalid user_id")
}

func mapServiceError(err error) error {
	if err == nil {
		return nil
	}
	var fiberErr *fiber.Error
	if errors.As(err, &fiberErr) {
		return fiberErr
	}

	switch {
	case errors.Is(err, domain.ErrNotFound):
		return fiber.NewError(http.StatusNotFound, err.Error())
	case errors.Is(err, domain.ErrConflict):
		return fiber.NewError(http.StatusConflict, err.Error())
	case errors.Is(err, domain.ErrValidation),
		errors.Is(err, domain.ErrInvalidState),
		errors.Is(err, domain.ErrOverReceipt),
		errors.Is(err, domain.ErrProductNotInOrder):
		return fiber.NewError(http.StatusBadRequest, err.Error())
	case errors.Is(err, domain.ErrUnauthorized):
		return fiber.NewError(http.StatusUnauthorized, err.Error())
	case errors.Is(err, domain.ErrForbidden):
		return fiber.NewError(http.StatusForbidden, err.Error())
	default:
		return fiber.NewError(http.StatusInternalServerError, err.Error())
	}
}

func (h *PurchaseHandler) CreateSupplier(c *fiber.Ctx) error {
	tenantID, err := getTenantID(c)
	if err != nil {
		return err
	}

	var sup domain.Supplier
	if err := c.BodyParser(&sup); err != nil {
		return fiber.NewError(http.StatusBadRequest, err.Error())
	}
	sup.ID = uuid.Nil
	sup.TenantID = tenantID

	created, err := h.service.CreateSupplier(c.Context(), &sup)
	if err != nil {
		return mapServiceError(err)
	}
	return c.Status(http.StatusCreated).JSON(created)
}

func (h *PurchaseHandler) ListSuppliers(c *fiber.Ctx) error {
	tenantID, err := getTenantID(c)
	if err != nil {
		return err
	}

	list, err := h.service.ListSuppliers(c.Context(), tenantID)
	if err != nil {
		return mapServiceError(err)
	}
	return c.JSON(list)
}

func (h *PurchaseHandler) GetSupplierByID(c *fiber.Ctx) error {
	tenantID, err := getTenantID(c)
	if err != nil {
		return err
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid id format")
	}

	sup, err := h.service.GetSupplierByID(c.Context(), tenantID, id)
	if err != nil {
		return mapServiceError(err)
	}
	return c.JSON(sup)
}

func (h *PurchaseHandler) UpdateSupplier(c *fiber.Ctx) error {
	tenantID, err := getTenantID(c)
	if err != nil {
		return err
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

	updated, err := h.service.UpdateSupplier(c.Context(), &sup)
	if err != nil {
		return mapServiceError(err)
	}
	return c.JSON(updated)
}

func (h *PurchaseHandler) DeleteSupplier(c *fiber.Ctx) error {
	tenantID, err := getTenantID(c)
	if err != nil {
		return err
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid id format")
	}

	if err := h.service.DeleteSupplier(c.Context(), tenantID, id); err != nil {
		return mapServiceError(err)
	}
	return c.SendStatus(http.StatusNoContent)
}

func (h *PurchaseHandler) CreatePO(c *fiber.Ctx) error {
	tenantID, err := getTenantID(c)
	if err != nil {
		return err
	}

	var po domain.PurchaseOrder
	if err := c.BodyParser(&po); err != nil {
		return fiber.NewError(http.StatusBadRequest, err.Error())
	}
	po.ID = uuid.Nil
	po.TenantID = tenantID

	created, err := h.service.CreatePO(c.Context(), &po)
	if err != nil {
		return mapServiceError(err)
	}
	return c.Status(http.StatusCreated).JSON(created)
}

func (h *PurchaseHandler) ListPOs(c *fiber.Ctx) error {
	tenantID, err := getTenantID(c)
	if err != nil {
		return err
	}
	status := c.Query("status")

	list, err := h.service.ListPOs(c.Context(), tenantID, status)
	if err != nil {
		return mapServiceError(err)
	}
	return c.JSON(list)
}

func (h *PurchaseHandler) GetPOByID(c *fiber.Ctx) error {
	tenantID, err := getTenantID(c)
	if err != nil {
		return err
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid id format")
	}

	po, err := h.service.GetPOByID(c.Context(), tenantID, id)
	if err != nil {
		return mapServiceError(err)
	}
	return c.JSON(po)
}

func (h *PurchaseHandler) UpdatePO(c *fiber.Ctx) error {
	tenantID, err := getTenantID(c)
	if err != nil {
		return err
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

	updated, err := h.service.UpdatePO(c.Context(), &po)
	if err != nil {
		return mapServiceError(err)
	}
	return c.JSON(updated)
}

func (h *PurchaseHandler) ApprovePO(c *fiber.Ctx) error {
	tenantID, err := getTenantID(c)
	if err != nil {
		return err
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid id format")
	}

	if err := h.service.ApprovePO(c.Context(), tenantID, id); err != nil {
		return mapServiceError(err)
	}
	return c.JSON(fiber.Map{"status": string(domain.POStatusApproved)})
}

func (h *PurchaseHandler) CancelPO(c *fiber.Ctx) error {
	tenantID, err := getTenantID(c)
	if err != nil {
		return err
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid id format")
	}

	if err := h.service.CancelPO(c.Context(), tenantID, id); err != nil {
		return mapServiceError(err)
	}
	return c.JSON(fiber.Map{"status": string(domain.POStatusCancelled)})
}

func (h *PurchaseHandler) DeletePO(c *fiber.Ctx) error {
	tenantID, err := getTenantID(c)
	if err != nil {
		return err
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid id format")
	}

	if err := h.service.DeletePO(c.Context(), tenantID, id); err != nil {
		return mapServiceError(err)
	}
	return c.SendStatus(http.StatusNoContent)
}

func (h *PurchaseHandler) CreateGoodsReceipt(c *fiber.Ctx) error {
	var req domain.GoodsReceipt
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	reqCtx := context.Context(c.Context())

	if authHeader := strings.TrimSpace(c.Get("Authorization")); authHeader != "" {
		reqCtx = service.WithBearerToken(reqCtx, authHeader)
	}

	if req.TenantID == uuid.Nil {
		if tenantStr := strings.TrimSpace(c.Get("X-Tenant-ID")); tenantStr != "" {
			if tid, err := uuid.Parse(tenantStr); err == nil {
				req.TenantID = tid
			}
		}
	}

	if req.ReceivedBy == uuid.Nil {
		if userStr := strings.TrimSpace(c.Get("X-User-ID")); userStr != "" {
			if uid, err := uuid.Parse(userStr); err == nil {
				req.ReceivedBy = uid
			}
		}
	}

	if uid, ok := reqCtx.Value("user_id").(uuid.UUID); ok && uid != uuid.Nil {
		reqCtx = service.WithUserID(reqCtx, uid)
	} else if req.ReceivedBy != uuid.Nil {
		reqCtx = service.WithUserID(reqCtx, req.ReceivedBy)
	}

	created, err := h.service.CreateGoodsReceipt(reqCtx, &req)
	if err != nil {
		return fiber.NewError(http.StatusInternalServerError, "Error creating goods receipt: "+err.Error())
	}

	return c.Status(fiber.StatusCreated).JSON(created)
}

func (h *PurchaseHandler) ListGoodsReceipts(c *fiber.Ctx) error {
	tenantID, err := getTenantID(c)
	if err != nil {
		return err
	}

	var poIDPtr *uuid.UUID
	if poIDStr := c.Query("purchase_order_id"); poIDStr != "" {
		parsed, err := uuid.Parse(poIDStr)
		if err != nil {
			return fiber.NewError(http.StatusBadRequest, "invalid purchase_order_id format")
		}
		poIDPtr = &parsed
	}

	list, err := h.service.ListGoodsReceipts(c.Context(), tenantID, poIDPtr)
	if err != nil {
		return mapServiceError(err)
	}
	return c.JSON(list)
}

func (h *PurchaseHandler) GetGoodsReceiptByID(c *fiber.Ctx) error {
	tenantID, err := getTenantID(c)
	if err != nil {
		return err
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid id format")
	}

	gr, err := h.service.GetGoodsReceiptByID(c.Context(), tenantID, id)
	if err != nil {
		return mapServiceError(err)
	}
	return c.JSON(gr)
}
