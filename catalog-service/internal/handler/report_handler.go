package handler

import (
	"catalog-service/internal/service"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jrsoftwaresolutions/jims/reporting-core/excel"
	"github.com/jrsoftwaresolutions/jims/reporting-core/model"
	"github.com/jrsoftwaresolutions/jims/reporting-core/pdf"
)

func (h *CatalogHandler) ExportProductsCatalogPdf(c *fiber.Ctx) error {
	reportReq, err := h.buildProductsReportRequest(c)
	if err != nil {
		return err
	}

	pdfBytes, err := pdf.GeneratePdf(*reportReq)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	c.Set("Content-Type", "application/pdf")
	c.Set("Content-Disposition", "attachment; filename=catalogo_productos.pdf")
	return c.Send(pdfBytes)
}

func (h *CatalogHandler) ExportCategoriesPdf(c *fiber.Ctx) error {
	reportReq, err := h.buildCategoriesReportRequest(c)
	if err != nil {
		return err
	}

	pdfBytes, err := pdf.GeneratePdf(*reportReq)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	c.Set("Content-Type", "application/pdf")
	c.Set("Content-Disposition", "attachment; filename=catalogo_categorias.pdf")
	return c.Send(pdfBytes)
}

func (h *CatalogHandler) ExportProductsCatalogExcel(c *fiber.Ctx) error {
	reportReq, err := h.buildProductsReportRequest(c)
	if err != nil {
		return err
	}

	excelBytes, err := excel.GenerateExcel(*reportReq)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	c.Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Set("Content-Disposition", "attachment; filename=catalogo_productos.xlsx")
	return c.Send(excelBytes)
}

func (h *CatalogHandler) ExportCategoriesExcel(c *fiber.Ctx) error {
	reportReq, err := h.buildCategoriesReportRequest(c)
	if err != nil {
		return err
	}

	excelBytes, err := excel.GenerateExcel(*reportReq)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	c.Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Set("Content-Disposition", "attachment; filename=catalogo_categorias.xlsx")
	return c.Send(excelBytes)
}

func (h *CatalogHandler) buildProductsReportRequest(c *fiber.Ctx) (*model.ReportRequest, error) {
	authHeader := c.Get("Authorization")
	tenantID, ok := c.Locals("tenant_id").(uuid.UUID)
	if !ok {
		return nil, fiber.NewError(fiber.StatusUnauthorized, "unauthorized access or missing tenant context")
	}

	userID, ok := c.Locals("user_id").(uuid.UUID)
	if !ok {
		return nil, fiber.NewError(fiber.StatusUnauthorized, "unauthorized access or missing user context")
	}

	// 1. Detectar idioma (por query param ?lang=en o header Accept-Language, por defecto "es")
	lang := c.Query("lang", "es")
	if strings.HasPrefix(c.Get("Accept-Language"), "en") {
		lang = "en"
	}

	products, err := h.catalogService.ListProducts(tenantID)
	if err != nil {
		return nil, fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	var data [][]interface{}

	for _, p := range products {
		// Extraer nombre y descripción del mapa según el idioma
		prodName := getLocalizedValue(p.Name, lang)
		prodDesc := getLocalizedValue(p.Description, lang)
		catName := ""
		if p.Category != nil {
			catName = getLocalizedValue(p.Category.Name, lang)
		}

		// Traducir estatus según el idioma
		status := "Inactivo"
		if lang == "en" {
			status = "Inactive"
		}
		if p.IsActive {
			status = "Activo"
			if lang == "en" {
				status = "Active"
			}
		}

		data = append(data, []interface{}{
			prodName,
			prodDesc,
			p.SKU,
			catName,
			status,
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
	}

	// Textos estáticos del reporte traducidos
	reportTitle := "Reporte Catálogo de Productos"
	reportSubtitle := "Listado general de productos registrados"
	colNames := []string{"Nombre", "Descripción", "SKU", "Categoría", "Estado"}
	summaryLabel := "Total de Productos"

	if lang == "en" {
		reportTitle = "Product Catalog Report"
		reportSubtitle = "General list of registered products"
		colNames = []string{"Name", "Description", "SKU", "Category", "Status"}
		summaryLabel = "Total Products"
	}

	// Supongamos 5 columnas: ["Nombre", "Descripción", "SKU", "Categoría", "Estado"]
	// Los anchos deben sumar 12 (ej: 3 + 4 + 2 + 2 + 1 = 12)
	columnWidths := []int{3, 4, 2, 2, 1}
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
			summaryLabel: len(products),
		}).
		Build()

	return &req, nil
}

func (h *CatalogHandler) buildCategoriesReportRequest(c *fiber.Ctx) (*model.ReportRequest, error) {
	authHeader := c.Get("Authorization")
	tenantID, ok := c.Locals("tenant_id").(uuid.UUID)
	if !ok {
		return nil, fiber.NewError(fiber.StatusUnauthorized, "unauthorized access or missing tenant context")
	}

	userID, ok := c.Locals("user_id").(uuid.UUID)
	if !ok {
		return nil, fiber.NewError(fiber.StatusUnauthorized, "unauthorized access or missing user context")
	}

	// 1. Detectar idioma (por query param ?lang=en o header Accept-Language, por defecto "es")
	lang := c.Query("lang", "es")
	if strings.HasPrefix(c.Get("Accept-Language"), "en") {
		lang = "en"
	}

	categories, err := h.catalogService.ListCategories(tenantID)
	if err != nil {
		return nil, fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	var data [][]interface{}

	for _, cat := range categories {
		catName := getLocalizedValue(cat.Name, lang)

		catParent := "-"
		if cat.Parent != nil {
			catParent = getLocalizedValue(cat.Parent.Name, lang)
		}

		createdAt := cat.CreatedAt.Format("02/01/2006 15:04")

		data = append(data, []interface{}{
			catName,
			cat.Slug,
			catParent,
			createdAt,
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
	}

	reportTitle := "Reporte Catálogo de Categorías"
	reportSubtitle := "Listado general de categorías registradas"
	colNames := []string{"Nombre", "Slug", "Categoría Padre", "Fecha de Creación"}
	summaryLabel := "Total de Categorías"

	if lang == "en" {
		reportTitle = "Category Catalog Report"
		reportSubtitle = "General list of registered categories"
		colNames = []string{"Name", "Slug", "Parent Category", "Created At"}
		summaryLabel = "Total Categories"
	}

	companyName := "JIMS Enterprise"
	if tenantName != "" {
		companyName = "JIMS Enterprise - " + tenantName
	}

	// 4 columnas que suman 12: Nombre (4), Slug (3), Categoría Padre (3), Fecha (2)
	columnWidths := []int{4, 3, 3, 2}

	req := model.NewReportBuilder(reportTitle).
		WithSubtitle(reportSubtitle).
		WithOrientation(model.Portrait).
		WithCompany(companyName, "").
		WithUser(userName, userEmail, userRole).
		WithColumns(colNames).
		WithColumnWidths(columnWidths).
		WithLanguage(lang).
		WithData(data).
		WithSummary(map[string]interface{}{
			summaryLabel: len(categories),
		}).
		Build()

	return &req, nil
}

// Helper auxiliar para extraer el valor del map con fallback seguro
func getLocalizedValue(localizedMap map[string]string, lang string) string {
	if localizedMap == nil {
		return ""
	}
	if val, ok := localizedMap[lang]; ok && val != "" {
		return val
	}
	// Fallback a español si no existe el idioma solicitado
	if val, ok := localizedMap["es"]; ok && val != "" {
		return val
	}
	// Fallback a inglés o cualquier primer valor disponible
	for _, val := range localizedMap {
		if val != "" {
			return val
		}
	}
	return ""
}
