package handler

import (
	"mime/multipart"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"catalog-service/internal/service"
)

type CatalogHandler struct {
	catalogService service.CatalogService
}

func NewCatalogHandler(catalogService service.CatalogService) *CatalogHandler {
	return &CatalogHandler{
		catalogService: catalogService,
	}
}

func (h *CatalogHandler) CreateCategory(c *fiber.Ctx) error {
	tenantID, err := getTenantIDFromContext(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "invalid or missing tenant_id in context",
		})
	}

	var dto service.CreateCategoryDTO
	if err := c.BodyParser(&dto); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	dto.TenantID = tenantID

	category, err := h.catalogService.CreateCategory(dto)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(category)
}

func (h *CatalogHandler) ListCategories(c *fiber.Ctx) error {
	tenantID, err := getTenantIDFromContext(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "invalid or missing tenant_id in context",
		})
	}

	categories, err := h.catalogService.ListCategories(tenantID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(categories)
}

func (h *CatalogHandler) CreateProduct(c *fiber.Ctx) error {
	tenantID, err := getTenantIDFromContext(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "invalid or missing tenant_id in context",
		})
	}

	var dto service.CreateProductDTO
	if err := c.BodyParser(&dto); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	dto.TenantID = tenantID

	product, err := h.catalogService.CreateProduct(dto)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(product)
}

func (h *CatalogHandler) ListProducts(c *fiber.Ctx) error {
	tenantID, err := getTenantIDFromContext(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "invalid or missing tenant_id in context",
		})
	}

	products, err := h.catalogService.ListProducts(tenantID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(products)
}

func (h *CatalogHandler) UploadProductImages(c *fiber.Ctx) error {
	tenantID, err := getTenantIDFromContext(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "invalid or missing tenant_id in context",
		})
	}

	productIDParam := c.Params("id")
	productID, err := uuid.Parse(productIDParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid product id format",
		})
	}

	form, err := c.MultipartForm()
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "failed to parse multipart form",
		})
	}

	files := form.File["images"]
	if len(files) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "no images field provided in request",
		})
	}

	var fileHeaders []*multipart.FileHeader
	for _, file := range files {
		fileHeaders = append(fileHeaders, file)
	}

	product, err := h.catalogService.UploadProductImages(tenantID, productID, fileHeaders)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(product)
}

func getTenantIDFromContext(c *fiber.Ctx) (uuid.UUID, error) {
	tenantIDVal := c.Locals("tenant_id")
	if tenantIDVal == nil {
		return uuid.Nil, fiber.ErrUnauthorized
	}

	switch v := tenantIDVal.(type) {
	case string:
		return uuid.Parse(v)
	case uuid.UUID:
		return v, nil
	default:
		return uuid.Nil, fiber.ErrUnauthorized
	}
}

func (h *CatalogHandler) ServeProductImage(c *fiber.Ctx) error {
	fileIDParam := c.Params("id")
	fileID, err := uuid.Parse(fileIDParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid file id format",
		})
	}

	stream, contentType, err := h.catalogService.GetProductImage(c.Context(), fileID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	c.Set(fiber.HeaderContentType, contentType)
	return c.SendStream(stream)
}

func (h *CatalogHandler) BulkImportProducts(c *fiber.Ctx) error {
	tenantIDRaw := c.Locals("tenant_id")
	tenantID, ok := tenantIDRaw.(uuid.UUID)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "unauthorized access")
	}

	// Estructura contenedora del payload masivo desde el frontend
	var requestBody struct {
		Items []service.BulkProductWithImagesDTO `json:"items"`
	}

	if err := c.BodyParser(&requestBody); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}

	// Invocamos al servicio con el tenant ID y los items estructurados
	result, err := h.catalogService.BulkImportWithPreuploadedImages(c.Context(), tenantID, requestBody.Items)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	return c.Status(fiber.StatusCreated).JSON(result)
}
