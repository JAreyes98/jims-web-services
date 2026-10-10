package repository

import (
	"catalog-service/internal/domain"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"gorm.io/gorm"
)

type CatalogRepository interface {
	CreateCategory(category *domain.Category) error
	GetCategoryByID(tenantID, id uuid.UUID) (*domain.Category, error)
	ListCategories(tenantID uuid.UUID) ([]domain.Category, error)

	CreateProduct(product *domain.Product) error
	GetProductByID(tenantID, id uuid.UUID) (*domain.Product, error)
	ListProducts(tenantID uuid.UUID) ([]domain.Product, error)
	UpdateProductImages(tenantID, productID uuid.UUID, urls []string) error
}

type catalogRepository struct {
	db *gorm.DB
}

func NewCatalogRepository(db *gorm.DB) CatalogRepository {
	return &catalogRepository{db: db}
}

func (r *catalogRepository) CreateCategory(category *domain.Category) error {
	return r.db.Create(category).Error
}

func (r *catalogRepository) GetCategoryByID(tenantID, id uuid.UUID) (*domain.Category, error) {
	var category domain.Category
	err := r.db.Preload("Parent").Where("tenant_id = ? AND id = ?", tenantID, id).First(&category).Error
	if err != nil {
		return nil, err
	}
	return &category, nil
}

func (r *catalogRepository) ListCategories(tenantID uuid.UUID) ([]domain.Category, error) {
	var categories []domain.Category
	err := r.db.Preload("Parent").Where("tenant_id = ?", tenantID).Find(&categories).Error
	return categories, err
}

func (r *catalogRepository) CreateProduct(product *domain.Product) error {
	return r.db.Create(product).Error
}

func (r *catalogRepository) GetProductByID(tenantID, id uuid.UUID) (*domain.Product, error) {
	var product domain.Product
	err := r.db.Preload("Category").Where("tenant_id = ? AND id = ?", tenantID, id).First(&product).Error
	if err != nil {
		return nil, err
	}
	return &product, nil
}

func (r *catalogRepository) ListProducts(tenantID uuid.UUID) ([]domain.Product, error) {
	var products []domain.Product
	err := r.db.Preload("Category").Where("tenant_id = ?", tenantID).Find(&products).Error
	return products, err
}

func (r *catalogRepository) UpdateProductImages(tenantID, productID uuid.UUID, urls []string) error {
	return r.db.Model(&domain.Product{}).
		Where("tenant_id = ? AND id = ?", tenantID, productID).
		Update("image_urls", pq.Array(urls)).Error
}
