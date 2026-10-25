package service

import (
	"context"
	"fmt"
	"io"
	"mime/multipart"

	"github.com/google/uuid"

	"catalog-service/internal/client"
	"catalog-service/internal/domain"
	"catalog-service/internal/repository"
)

type CreateCategoryDTO struct {
	TenantID uuid.UUID            `json:"tenant_id"`
	ParentID *uuid.UUID           `json:"parent_id"`
	Name     domain.JSONStringMap `json:"name"`
	Slug     string               `json:"slug"`
}

type CreateProductDTO struct {
	TenantID      uuid.UUID            `json:"tenant_id"`
	CategoryID    *uuid.UUID           `json:"category_id"`
	SKU           string               `json:"sku"`
	Barcode       string               `json:"barcode"`
	Name          domain.JSONStringMap `json:"name"`
	Description   domain.JSONStringMap `json:"description"`
	UnitOfMeasure string               `json:"unit_of_measure"`
	Metadata      domain.JSONMap       `json:"metadata"`
}

type PresignedUploadRequest struct {
	TenantID uuid.UUID `json:"tenant_id"`
	Files    []struct {
		Filename    string `json:"filename"`
		ContentType string `json:"content_type"`
	} `json:"files"`
}

type PresignedUploadResponse struct {
	Uploads []struct {
		Filename  string `json:"filename"`
		UploadURL string `json:"upload_url"` // URL temporal para subir el archivo
		FileID    string `json:"file_id"`    // Identificador final que tendrá la imagen
	} `json:"uploads"`
}

type BulkProductWithImagesDTO struct {
	SKU           string   `json:"sku"`
	Barcode       string   `json:"barcode"`
	NameES        string   `json:"name_es"`
	NameEN        string   `json:"name_en"`
	CategorySlug  string   `json:"category_slug"`
	UnitOfMeasure string   `json:"unit_of_measure"`
	ImageIDs      []string `json:"image_ids"` // IDs de las imágenes ya subidas en el Paso 2
}

type BulkImportResult struct {
	TotalProcessed int      `json:"total_processed"`
	SuccessCount   int      `json:"success_count"`
	Errors         []string `json:"errors,omitempty"`
}

type CatalogService interface {
	CreateCategory(dto CreateCategoryDTO) (*domain.Category, error)
	ListCategories(tenantID uuid.UUID) ([]domain.Category, error)
	CreateProduct(dto CreateProductDTO) (*domain.Product, error)
	ListProducts(tenantID uuid.UUID) ([]domain.Product, error)
	UploadProductImages(tenantID, productID uuid.UUID, files []*multipart.FileHeader) (*domain.Product, error)
	GetProductImage(ctx context.Context, fileID uuid.UUID) (io.ReadCloser, string, error)
	BulkImportWithPreuploadedImages(ctx context.Context, tenantID uuid.UUID, items []BulkProductWithImagesDTO) (*BulkImportResult, error)
}

type catalogService struct {
	repo          repository.CatalogRepository
	storageClient client.StorageClient
}

func NewCatalogService(repo repository.CatalogRepository, storageClient client.StorageClient) CatalogService {
	return &catalogService{
		repo:          repo,
		storageClient: storageClient,
	}
}

func (s *catalogService) CreateCategory(dto CreateCategoryDTO) (*domain.Category, error) {
	category := &domain.Category{
		TenantID: dto.TenantID,
		ParentID: dto.ParentID,
		Name:     dto.Name,
		Slug:     dto.Slug,
	}
	if err := s.repo.CreateCategory(category); err != nil {
		return nil, err
	}
	return category, nil
}

func (s *catalogService) ListCategories(tenantID uuid.UUID) ([]domain.Category, error) {
	return s.repo.ListCategories(tenantID)
}

func (s *catalogService) CreateProduct(dto CreateProductDTO) (*domain.Product, error) {
	product := &domain.Product{
		TenantID:      dto.TenantID,
		CategoryID:    dto.CategoryID,
		SKU:           dto.SKU,
		Barcode:       dto.Barcode,
		Name:          dto.Name,
		Description:   dto.Description,
		UnitOfMeasure: dto.UnitOfMeasure,
		Metadata:      dto.Metadata,
		IsActive:      true,
	}
	if err := s.repo.CreateProduct(product); err != nil {
		return nil, err
	}
	return product, nil
}

func (s *catalogService) ListProducts(tenantID uuid.UUID) ([]domain.Product, error) {
	return s.repo.ListProducts(tenantID)
}

func (s *catalogService) UploadProductImages(tenantID, productID uuid.UUID, files []*multipart.FileHeader) (*domain.Product, error) {
	product, err := s.repo.GetProductByID(tenantID, productID)
	if err != nil {
		return nil, err
	}

	var newURLs []string
	for _, fileHeader := range files {
		file, err := fileHeader.Open()
		if err != nil {
			return nil, fmt.Errorf("failed to open file %s: %w", fileHeader.Filename, err)
		}

		contentType := fileHeader.Header.Get("Content-Type")
		if contentType == "" {
			contentType = "application/octet-stream"
		}

		// Llamada ajustada al cliente de storage usando el stream del archivo
		uploadResp, err := s.storageClient.UploadFile(context.Background(), file, fileHeader.Filename, contentType)
		_ = file.Close()
		if err != nil {
			return nil, fmt.Errorf("failed to upload image %s: %w", fileHeader.Filename, err)
		}

		// Construye la URL pública del endpoint de vista estandarizado
		//url := s.storageClient.BuildViewURL(uploadResp.FileID)
		url := fmt.Sprintf("/catalog/api/v1/images/%s", uploadResp.FileID)
		newURLs = append(newURLs, url)
	}

	updatedURLs := append(product.ImageURLs, newURLs...)
	if err := s.repo.UpdateProductImages(tenantID, productID, updatedURLs); err != nil {
		return nil, err
	}

	product.ImageURLs = updatedURLs
	return product, nil
}

func (s *catalogService) GetProductImage(ctx context.Context, fileID uuid.UUID) (io.ReadCloser, string, error) {
	return s.storageClient.ViewFile(ctx, fileID)
}

func (s *catalogService) BulkImportWithPreuploadedImages(ctx context.Context, tenantID uuid.UUID, items []BulkProductWithImagesDTO) (*BulkImportResult, error) {
	result := &BulkImportResult{
		TotalProcessed: len(items),
		Errors:         []string{},
	}

	// Obtener categorías para mapeo rápido
	categories, err := s.repo.ListCategories(tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch categories: %w", err)
	}

	catMap := make(map[string]uuid.UUID)
	for _, cat := range categories {
		catMap[cat.Slug] = cat.ID
	}

	for i, item := range items {
		categoryID, exists := catMap[item.CategorySlug]
		if !exists {
			result.Errors = append(result.Errors, fmt.Sprintf("Row %d (SKU: %s): Category slug '%s' not found", i+1, item.SKU, item.CategorySlug))
			continue
		}

		// Construir URLs definitivas de las imágenes a partir de los FileIDs pregenerados
		var finalImageURLs []string
		for _, fileID := range item.ImageIDs {
			url := fmt.Sprintf("/catalog/api/v1/images/%s", fileID)
			finalImageURLs = append(finalImageURLs, url)
		}

		product := &domain.Product{
			TenantID:      tenantID,
			CategoryID:    &categoryID,
			SKU:           item.SKU,
			Barcode:       item.Barcode,
			Name:          domain.JSONStringMap{"es": item.NameES, "en": item.NameEN},
			Description:   domain.JSONStringMap{"es": "", "en": ""},
			UnitOfMeasure: item.UnitOfMeasure,
			ImageURLs:     finalImageURLs,
			IsActive:      true,
		}

		if err := s.repo.CreateProduct(product); err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("Row %d (SKU: %s): %v", i+1, item.SKU, err))
			continue
		}

		result.SuccessCount++
	}

	return result, nil
}
