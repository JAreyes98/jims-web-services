package handler

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jrsoftwaresolutions/jims/reporting-core/excel"
	"github.com/jrsoftwaresolutions/jims/reporting-core/model"
	"github.com/jrsoftwaresolutions/jims/reporting-core/pdf"
)

func (h *AuthHandler) buildUsersReportRequest(c *fiber.Ctx) (*model.ReportRequest, error) {
	tenantID, ok := c.Locals("tenant_id").(uuid.UUID)
	if !ok {
		return nil, fiber.NewError(fiber.StatusUnauthorized, "unauthorized access or missing tenant context")
	}

	userID, ok := c.Locals("user_id").(uuid.UUID)
	if !ok {
		return nil, fiber.NewError(fiber.StatusUnauthorized, "unauthorized access or missing user context")
	}

	users, err := h.authService.ListUsersByTenant(tenantID)
	if err != nil {
		return nil, fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	lang := c.Query("lang", "es")
	if strings.HasPrefix(c.Get("Accept-Language"), "en") {
		lang = "en"
	}

	var userName, userEmail, userRole string
	var data [][]interface{}

	for _, u := range users {
		if u.ID == userID {
			userName = u.FullName
			userEmail = u.Email
			userRole = string(u.Role.Name)
		}

		// Traducir estado según el idioma
		status := "Inactivo"
		if lang == "en" {
			status = "Inactive"
		}
		if u.IsActive {
			status = "Activo"
			if lang == "en" {
				status = "Active"
			}
		}

		data = append(data, []interface{}{
			u.FullName,
			u.Email,
			string(u.Role.Name),
			status,
		})
	}

	// Textos estáticos traducidos
	reportTitle := "Reporte de Usuarios del Sistema"
	reportSubtitle := "Listado general de personal registrado"
	colNames := []string{"Nombre Completo", "Correo Electrónico", "Rol", "Estado"}
	summaryLabel := "Total de Usuarios"

	if lang == "en" {
		reportTitle = "System Users Report"
		reportSubtitle = "General list of registered personnel"
		colNames = []string{"Full Name", "Email", "Role", "Status"}
		summaryLabel = "Total Users"
	}

	// Anchos personalizados para 4 columnas que suman 12 (Nombre: 4, Correo: 4, Rol: 2, Estado: 2)
	columnWidths := []int{4, 4, 2, 2}

	req := model.NewReportBuilder(reportTitle).
		WithSubtitle(reportSubtitle).
		WithOrientation(model.Portrait).
		WithCompany("JIMS Enterprise", "").
		WithUser(userName, userEmail, userRole).
		WithColumns(colNames).
		WithColumnWidths(columnWidths).
		WithLanguage(lang).
		WithData(data).
		WithSummary(map[string]interface{}{
			summaryLabel: len(users),
		}).
		Build()

	return &req, nil
}

func (h *AuthHandler) ExportUsersPdf(c *fiber.Ctx) error {
	reportReq, err := h.buildUsersReportRequest(c)
	if err != nil {
		return err
	}

	pdfBytes, err := pdf.GeneratePdf(*reportReq)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	c.Set("Content-Type", "application/pdf")
	c.Set("Content-Disposition", "attachment; filename=usuarios_reporte.pdf")
	return c.Send(pdfBytes)
}

func (h *AuthHandler) ExportUsersExcel(c *fiber.Ctx) error {
	reportReq, err := h.buildUsersReportRequest(c)
	if err != nil {
		return err
	}

	excelBytes, err := excel.GenerateExcel(*reportReq)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	c.Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Set("Content-Disposition", "attachment; filename=usuarios_reporte.xlsx")
	return c.Send(excelBytes)
}
