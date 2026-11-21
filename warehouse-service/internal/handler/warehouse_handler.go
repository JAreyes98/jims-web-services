package handler

import (
	"bytes"
	"fmt"
	"html/template"
	"net/http"
	"time"
	"warehouse-service/internal/domain"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type InventoryHandler struct {
	usecase domain.InventoryUseCase
}

func NewInventoryHandler(u domain.InventoryUseCase) *InventoryHandler {
	return &InventoryHandler{usecase: u}
}

type StockReportView struct {
	WarehouseName string
	WarehouseCode string
	TenantID      string
	GeneratedAt   string
	Items         []StockReportItemView
}

type StockReportItemView struct {
	BinCode   string
	ProductID string
	Quantity  float64
	Reserved  float64
	Available float64
	UnitCost  string
	IsLow     bool
}

// --- Warehouse Handlers ---

func (h *InventoryHandler) CreateWarehouse(c *fiber.Ctx) error {
	var req domain.CreateWarehouseRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid request body")
	}

	tenantID, err := getTenantIDFromContext(c)
	if err != nil {
		return fiber.NewError(http.StatusUnauthorized, "unauthorized: missing or invalid tenant_id")
	}

	wh, err := h.usecase.CreateWarehouse(c.Context(), tenantID, req)
	if err != nil {
		return fiber.NewError(http.StatusInternalServerError, err.Error())
	}

	return c.Status(http.StatusCreated).JSON(wh)
}

func (h *InventoryHandler) GetWarehouseByID(c *fiber.Ctx) error {
	tenantID, err := getTenantIDFromContext(c)
	if err != nil {
		return fiber.NewError(http.StatusUnauthorized, "unauthorized: missing or invalid tenant_id")
	}

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid warehouse id format")
	}

	wh, err := h.usecase.GetWarehouseByID(c.Context(), tenantID, id)
	if err != nil {
		return fiber.NewError(http.StatusNotFound, err.Error())
	}

	return c.JSON(wh)
}

func (h *InventoryHandler) ListWarehouses(c *fiber.Ctx) error {
	tenantID, err := getTenantIDFromContext(c)
	if err != nil {
		return fiber.NewError(http.StatusUnauthorized, "unauthorized: missing or invalid tenant_id")
	}

	warehouses, err := h.usecase.ListWarehouses(c.Context(), tenantID)
	if err != nil {
		return fiber.NewError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(warehouses)
}

// --- Zone Handlers ---

func (h *InventoryHandler) CreateZone(c *fiber.Ctx) error {
	var req domain.CreateZoneRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid request body")
	}

	if err := req.Validate(); err != nil {
		return fiber.NewError(http.StatusBadRequest, err.Error())
	}

	tenantID, err := getTenantIDFromContext(c)
	if err != nil {
		return fiber.NewError(http.StatusUnauthorized, "unauthorized: missing or invalid tenant_id")
	}

	zone, err := h.usecase.CreateZone(c.Context(), tenantID, req)
	if err != nil {
		return fiber.NewError(http.StatusInternalServerError, err.Error())
	}

	return c.Status(http.StatusCreated).JSON(zone)
}

func (h *InventoryHandler) GetZoneByID(c *fiber.Ctx) error {
	tenantID, err := getTenantIDFromContext(c)
	if err != nil {
		return fiber.NewError(http.StatusUnauthorized, "unauthorized: missing or invalid tenant_id")
	}

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid zone id format")
	}

	zone, err := h.usecase.GetZoneByID(c.Context(), tenantID, id)
	if err != nil {
		return fiber.NewError(http.StatusNotFound, err.Error())
	}

	return c.JSON(zone)
}

func (h *InventoryHandler) ListZones(c *fiber.Ctx) error {
	tenantID, err := getTenantIDFromContext(c)
	if err != nil {
		return fiber.NewError(http.StatusUnauthorized, "unauthorized: missing or invalid tenant_id")
	}

	warehouseID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid warehouse id format")
	}

	zones, err := h.usecase.ListZones(c.Context(), tenantID, warehouseID)
	if err != nil {
		return fiber.NewError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(zones)
}

// --- Bin Handlers ---

func (h *InventoryHandler) CreateBin(c *fiber.Ctx) error {
	var req domain.CreateBinRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid request body")
	}

	if err := req.Validate(); err != nil {
		return fiber.NewError(http.StatusBadRequest, err.Error())
	}

	tenantID, err := getTenantIDFromContext(c)
	if err != nil {
		return fiber.NewError(http.StatusUnauthorized, "unauthorized: missing or invalid tenant_id")
	}

	bin, err := h.usecase.CreateBin(c.Context(), tenantID, req)
	if err != nil {
		return fiber.NewError(http.StatusInternalServerError, err.Error())
	}

	return c.Status(http.StatusCreated).JSON(bin)
}

func (h *InventoryHandler) UpdateBin(c *fiber.Ctx) error {
	binID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid bin id format")
	}

	var req domain.CreateBinRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid request body")
	}

	tenantID, err := getTenantIDFromContext(c)
	if err != nil {
		return fiber.NewError(http.StatusUnauthorized, "unauthorized")
	}

	bin, err := h.usecase.UpdateBin(c.Context(), tenantID, binID, req)
	if err != nil {
		return fiber.NewError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(bin)
}

func (h *InventoryHandler) ListBins(c *fiber.Ctx) error {
	tenantID, err := getTenantIDFromContext(c)
	if err != nil {
		return fiber.NewError(http.StatusUnauthorized, "unauthorized: missing or invalid tenant_id")
	}

	zoneIDStr := c.Query("zone_id")
	var zoneID uuid.UUID
	if zoneIDStr != "" {
		parsedZoneID, err := uuid.Parse(zoneIDStr)
		if err != nil {
			return fiber.NewError(http.StatusBadRequest, "invalid zone_id format")
		}
		zoneID = parsedZoneID
	}

	bins, err := h.usecase.ListBins(c.Context(), tenantID, zoneID)
	if err != nil {
		return fiber.NewError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(bins)
}

func (h *InventoryHandler) GetBinByID(c *fiber.Ctx) error {
	tenantID, err := getTenantIDFromContext(c)
	if err != nil {
		return fiber.NewError(http.StatusUnauthorized, "unauthorized: missing or invalid tenant_id")
	}

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid bin id format")
	}

	bin, err := h.usecase.GetBinByID(c.Context(), tenantID, id)
	if err != nil {
		return fiber.NewError(http.StatusNotFound, err.Error())
	}

	return c.JSON(bin)
}

// --- Stock & Adjustments Handlers ---

func (h *InventoryHandler) ListStock(c *fiber.Ctx) error {
	tenantID, err := getTenantIDFromContext(c)
	if err != nil {
		return fiber.NewError(http.StatusUnauthorized, "unauthorized: missing or invalid tenant_id")
	}

	warehouseID, _ := uuid.Parse(c.Query("warehouse_id"))

	stock, err := h.usecase.ListStock(c.Context(), tenantID, warehouseID)
	if err != nil {
		return fiber.NewError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(stock)
}

func (h *InventoryHandler) GetStock(c *fiber.Ctx) error {
	tenantID, err := getTenantIDFromContext(c)
	if err != nil {
		return fiber.NewError(http.StatusUnauthorized, "unauthorized: missing or invalid tenant_id")
	}

	stockID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid stock id format")
	}

	stock, err := h.usecase.GetStockByID(c.Context(), tenantID, stockID)
	if err != nil {
		return fiber.NewError(http.StatusNotFound, err.Error())
	}

	return c.JSON(stock)
}

func (h *InventoryHandler) AdjustStock(c *fiber.Ctx) error {
	var req domain.CreateAdjustmentRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid request body")
	}

	if err := req.Validate(); err != nil {
		return fiber.NewError(http.StatusBadRequest, err.Error())
	}

	tenantID, err := getTenantIDFromContext(c)
	if err != nil {
		return fiber.NewError(http.StatusUnauthorized, "unauthorized: missing or invalid tenant_id")
	}

	userID, err := getUserIDFromContext(c)
	if err != nil {
		return fiber.NewError(http.StatusUnauthorized, "unauthorized: missing or invalid user_id")
	}

	adj, err := h.usecase.CreateAdjustment(c.Context(), tenantID, userID, req)
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, err.Error())
	}

	return c.Status(http.StatusCreated).JSON(adj)
}

func (h *InventoryHandler) RevertAdjustment(c *fiber.Ctx) error {
	var req domain.RevertAdjustmentRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid request body")
	}

	tenantID, err := getTenantIDFromContext(c)
	if err != nil {
		return fiber.NewError(http.StatusUnauthorized, "unauthorized: missing or invalid tenant_id")
	}

	userID, err := getUserIDFromContext(c)
	if err != nil {
		return fiber.NewError(http.StatusUnauthorized, "unauthorized: missing or invalid user_id")
	}

	if err := h.usecase.RevertAdjustment(c.Context(), tenantID, userID, req); err != nil {
		return fiber.NewError(http.StatusBadRequest, err.Error())
	}

	return c.SendStatus(http.StatusOK)
}

// --- Transfer Handlers ---

func (h *InventoryHandler) InitiateTransfer(c *fiber.Ctx) error {
	var req domain.InitiateTransferRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid request body")
	}

	if err := req.Validate(); err != nil {
		return fiber.NewError(http.StatusBadRequest, err.Error())
	}

	tenantID, err := getTenantIDFromContext(c)
	if err != nil {
		return fiber.NewError(http.StatusUnauthorized, "unauthorized: missing or invalid tenant_id")
	}

	userID, err := getUserIDFromContext(c)
	if err != nil {
		return fiber.NewError(http.StatusUnauthorized, "unauthorized: missing or invalid user_id")
	}

	transfer, err := h.usecase.InitiateTransfer(c.Context(), tenantID, userID, req)
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, err.Error())
	}

	return c.Status(http.StatusCreated).JSON(transfer)
}

func (h *InventoryHandler) ConfirmTransfer(c *fiber.Ctx) error {
	tenantID, err := getTenantIDFromContext(c)
	if err != nil {
		return fiber.NewError(http.StatusUnauthorized, "unauthorized: missing or invalid tenant_id")
	}

	userID, err := getUserIDFromContext(c)
	if err != nil {
		return fiber.NewError(http.StatusUnauthorized, "unauthorized: missing or invalid user_id")
	}

	transferID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid transfer id format")
	}

	if err := h.usecase.ConfirmTransfer(c.Context(), tenantID, userID, transferID); err != nil {
		return fiber.NewError(http.StatusBadRequest, err.Error())
	}

	return c.SendStatus(http.StatusOK)
}

func (h *InventoryHandler) RevertTransfer(c *fiber.Ctx) error {
	var req domain.RevertTransferRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid request body")
	}

	if err := req.Validate(); err != nil {
		return fiber.NewError(http.StatusBadRequest, err.Error())
	}

	tenantID, err := getTenantIDFromContext(c)
	if err != nil {
		return fiber.NewError(http.StatusUnauthorized, "unauthorized: missing or invalid tenant_id")
	}

	userID, err := getUserIDFromContext(c)
	if err != nil {
		return fiber.NewError(http.StatusUnauthorized, "unauthorized: missing or invalid user_id")
	}

	if err := h.usecase.RevertTransfer(c.Context(), tenantID, userID, req); err != nil {
		return fiber.NewError(http.StatusBadRequest, err.Error())
	}

	return c.SendStatus(http.StatusOK)
}

func (h *InventoryHandler) GetTransferByID(c *fiber.Ctx) error {
	tenantID, err := getTenantIDFromContext(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
	}

	transferID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid transfer id"})
	}

	transfer, err := h.usecase.GetTransferByID(c.UserContext(), tenantID, transferID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "transfer not found"})
	}

	return c.JSON(fiber.Map{"data": transfer})
}

func (h *InventoryHandler) ListTransfers(c *fiber.Ctx) error {
	tenantID, err := getTenantIDFromContext(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
	}

	filter := domain.TransferFilter{
		TenantID: tenantID,
	}

	if status := c.Query("status"); status != "" {
		s := domain.TransferStatus(status)
		filter.Status = &s
	}

	if prodID := c.Query("product_id"); prodID != "" {
		if parsed, err := uuid.Parse(prodID); err == nil {
			filter.ProductID = &parsed
		}
	}

	transfers, total, err := h.usecase.ListTransfers(c.UserContext(), filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"data":  transfers,
		"total": total,
	})
}

// --- Context Helpers ---

func getTenantIDFromContext(c *fiber.Ctx) (uuid.UUID, error) {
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

	return uuid.Nil, fiber.ErrUnauthorized
}

func getUserIDFromContext(c *fiber.Ctx) (uuid.UUID, error) {
	if val := c.Get("X-User-ID"); val != "" {
		return uuid.Parse(val)
	}

	if userToken, ok := c.Locals("user").(*jwt.Token); ok {
		if claims, ok := userToken.Claims.(jwt.MapClaims); ok {
			if userStr, ok := claims["sub"].(string); ok {
				return uuid.Parse(userStr)
			}
		}
	}

	return uuid.Nil, fiber.ErrUnauthorized
}

func (h *InventoryHandler) UpdateWarehouse(c *fiber.Ctx) error {
	tenantID, err := getTenantIDFromContext(c)
	if err != nil {
		return fiber.NewError(http.StatusUnauthorized, "unauthorized: missing or invalid tenant_id")
	}

	warehouseID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid warehouse id format")
	}

	var req domain.UpdateWarehouseRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid request body")
	}

	if err := req.Validate(); err != nil {
		return fiber.NewError(http.StatusBadRequest, err.Error())
	}

	wh, err := h.usecase.UpdateWarehouse(c.Context(), tenantID, warehouseID, req)
	if err != nil {
		return fiber.NewError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(wh)
}

// --- Reports Handlers ---
func (h *InventoryHandler) GenerateStockReportHTML(c *fiber.Ctx) error {
	tenantID, err := getTenantIDFromContext(c)
	if err != nil {
		return fiber.NewError(http.StatusUnauthorized, "unauthorized")
	}

	warehouseIDStr := c.Params("warehouse_id")
	warehouseID, err := uuid.Parse(warehouseIDStr)
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid warehouse_id format")
	}

	// 1. Obtener la bodega
	wh, err := h.usecase.GetWarehouseByID(c.Context(), tenantID, warehouseID)
	if err != nil {
		return fiber.NewError(http.StatusNotFound, "warehouse not found")
	}

	// 2. Obtener el stock de la bodega
	stockList, err := h.usecase.ListStock(c.Context(), tenantID, warehouseID)
	if err != nil {
		return fiber.NewError(http.StatusInternalServerError, "error fetching stock data")
	}

	// 3. Mapear los datos para la vista
	var items []StockReportItemView
	for _, st := range stockList {
		// Opcional: podrías buscar el código del bin si lo tienes a la mano
		items = append(items, StockReportItemView{
			BinCode:   st.BinID.String()[:8], // O el código real del Bin
			ProductID: st.ProductID.String(),
			Quantity:  st.Quantity,
			Reserved:  st.Reserved,
			Available: st.Available,
			UnitCost:  fmt.Sprintf("%.2f", st.UnitCost),
			IsLow:     st.Available <= 10, // Umbral de ejemplo
		})
	}

	viewData := StockReportView{
		WarehouseName: wh.Name["es"],
		WarehouseCode: wh.Code,
		TenantID:      tenantID.String(),
		GeneratedAt:   time.Now().Format("02/01/2006 15:04:05"),
		Items:         items,
	}

	// 4. Parsear y ejecutar la plantilla HTML
	tmpl, err := template.ParseFiles("templates/stock_report.html")
	if err != nil {
		return fiber.NewError(http.StatusInternalServerError, "error loading report template: "+err.Error())
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, viewData); err != nil {
		return fiber.NewError(http.StatusInternalServerError, "error rendering template: "+err.Error())
	}

	// 5. Responder con contenido HTML para impresión limpia
	c.Set("Content-Type", "text/html; charset=utf-8")
	return c.Send(buf.Bytes())
}
