package handler

import (
	"fmt"
	"strings"
	"time"
	"warehouse-service/internal/service"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jrsoftwaresolutions/jims/reporting-core/excel"
	"github.com/jrsoftwaresolutions/jims/reporting-core/model"
	"github.com/jrsoftwaresolutions/jims/reporting-core/pdf"
)

func (h *InventoryHandler) buildStockReportRequest(c *fiber.Ctx) (*model.ReportRequest, error) {
	authHeader := c.Get("Authorization")
	tenantID, ok := c.Locals("tenant_id").(uuid.UUID)
	if !ok {
		return nil, fiber.NewError(fiber.StatusUnauthorized, "unauthorized access or missing tenant context")
	}

	warehouseID, ok := c.Locals("warehouse_id").(uuid.UUID)

	userID, ok := c.Locals("user_id").(uuid.UUID)
	if !ok {
		return nil, fiber.NewError(fiber.StatusUnauthorized, "unauthorized access or missing user context")
	}

	// 1. Detectar idioma (por query param ?lang=en o header Accept-Language, por defecto "es")
	lang := c.Query("lang", "es")
	if strings.HasPrefix(c.Get("Accept-Language"), "en") {
		lang = "en"
	}

	stockList, err := h.usecase.ListStock(c.Context(), tenantID, warehouseID)
	if err != nil {
		return nil, fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	var data [][]interface{}

	for _, p := range stockList {

		isDamaged := "No"
		if p.Damaged > 0 {
			isDamaged = "Yes"
		}
		expiryDate := "-"
		if p.ExpiryDate != nil {
			if lang == "es" {
				expiryDate = p.ExpiryDate.Format("02/01/2006")
			} else {
				expiryDate = p.ExpiryDate.Format("01/02/2006")
			}
		}

		serialNumber := "-"
		if p.SerialNumber != "" {
			serialNumber = p.SerialNumber
		}

		updatedAt := ""
		if lang == "es" {
			updatedAt = p.UpdatedAt.Format("02/01/2006 15:04:05")
		} else {
			updatedAt = p.UpdatedAt.Format("01/02/2006 15:04:05")
		}

		binCode := "-"
		if p.Bin != nil {
			binCode = fmt.Sprintf("Rack: %s | Level: %s", p.Bin.Rack, p.Bin.Level)
		}

		data = append(data, []interface{}{

			p.ID,
			p.Quantity,
			binCode,
			isDamaged,
			expiryDate,
			serialNumber,
			p.UnitCost,
			updatedAt,
		})
	}

	identityClient := service.NewIdentityClient()
	userInfo, err := identityClient.GetUserByID(userID, strings.TrimPrefix(authHeader, "Bearer "))

	var userName, userEmail, userRole, tenantName string
	if err == nil && userInfo != nil {
		userName = userInfo.FullName
		userEmail = userInfo.Email
		userRole = userInfo.Role.Name
		tenantName = userInfo.Tenant.Name
	} else {
		fmt.Println("Failed to fetch user info from identity service: " + err.Error())
	}

	reportTitle := "Reporte de Inventario"
	reportSubtitle := "Listado general de stock de productos"
	colNames := []string{"ID", "Cantidad", "Ubicación", "Dañado", "Expiración", "Serial", "Costo Unitario", "Última Actualización"}
	summaryLabel := "Total de Items"

	if lang == "en" {
		reportTitle = "Stock Report"
		reportSubtitle = "General list of stock items"
		colNames = []string{"ID", "Quantity", "Bin", "Damaged", "Expiry Date", "Serial", "Unit Cost", "Last Updated"}
		summaryLabel = "Total Items"
	}

	columnWidths := []int{3, 1, 2, 1, 2, 1, 2}
	req := model.NewReportBuilder(reportTitle).
		WithSubtitle(reportSubtitle).
		WithOrientation(model.Portrait).
		WithCompany("JIMS Enterprise - "+tenantName, "").
		WithUser(userName, userEmail, userRole).
		WithColumns(colNames).
		WithColumnWidths(columnWidths).
		WithLanguage(lang).
		WithData(data).
		WithSummary(map[string]interface{}{
			summaryLabel: len(stockList),
		}).
		Build()

	return &req, nil
}

func (h *InventoryHandler) ExportStockReportPdf(c *fiber.Ctx) error {
	reportReq, err := h.buildStockReportRequest(c)
	if err != nil {
		return err
	}

	pdfBytes, err := pdf.GeneratePdf(*reportReq)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	c.Set("Content-Type", "application/pdf")
	c.Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s_%s.pdf", "InventoryStockReport", time.Now().Format("2006-01-02 15-04-05")))
	return c.Send(pdfBytes)
}

func (h *InventoryHandler) ExportStockInventoryExcel(c *fiber.Ctx) error {
	reportReq, err := h.buildStockReportRequest(c)
	if err != nil {
		return err
	}

	excelBytes, err := excel.GenerateExcel(*reportReq)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	c.Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s_%s.xlsx", "InventoryStockReport", time.Now().Format("2006-01-02 15-04-05")))
	return c.Send(excelBytes)
}
