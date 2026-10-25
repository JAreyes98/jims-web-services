package repository

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"inventory/identity-service/internal/domain"
)

type UserRepository interface {
	CreateTenant(tenant *domain.Tenant) error
	GetTenantBySlug(slug string) (*domain.Tenant, error)
	GetTenantApplications(tenantID uuid.UUID) ([]domain.Application, error)
	ListTenants() ([]domain.Tenant, error)
	UpdateTenantStatus(id uuid.UUID, isActive bool) error
	CreateUser(user *domain.User) error
	GetUserByEmail(tenantID uuid.UUID, email string) (*domain.User, error)
	GetUserWithPermissions(tenantID uuid.UUID, email string) (*domain.User, error)
	GetUserByID(id uuid.UUID) (*domain.User, error)
	ListUsersByTenant(tenantID uuid.UUID) ([]domain.User, error)
	UpdateUserStatus(id uuid.UUID, tenantID uuid.UUID, isActive bool) error
	UpdateUser(user *domain.User) error
	GetUserRawByID(id uuid.UUID) (*domain.User, error)
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) CreateTenant(tenant *domain.Tenant) error {
	return r.db.Create(tenant).Error
}

func (r *userRepository) GetTenantBySlug(slug string) (*domain.Tenant, error) {
	var tenant domain.Tenant
	err := r.db.Where("slug = ? AND is_active = ?", slug, true).First(&tenant).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &tenant, err
}

func (r *userRepository) GetTenantApplications(tenantID uuid.UUID) ([]domain.Application, error) {
	var tenant domain.Tenant
	err := r.db.Preload("Applications").Where("id = ?", tenantID).First(&tenant).Error
	if err != nil {
		return nil, err
	}
	return tenant.Applications, nil
}

func (r *userRepository) ListTenants() ([]domain.Tenant, error) {
	var tenants []domain.Tenant
	err := r.db.Preload("Applications").Find(&tenants).Error
	return tenants, err
}

func (r *userRepository) UpdateTenantStatus(id uuid.UUID, isActive bool) error {
	return r.db.Model(&domain.Tenant{}).Where("id = ?", id).Update("is_active", isActive).Error
}

func (r *userRepository) CreateUser(user *domain.User) error {
	return r.db.Create(user).Error
}

func (r *userRepository) GetUserByEmail(tenantID uuid.UUID, email string) (*domain.User, error) {
	var user domain.User
	err := r.db.Preload("Role").
		Where("tenant_id = ? AND email = ? AND is_active = ?", tenantID, email, true).
		First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &user, err
}

func (r *userRepository) GetUserWithPermissions(tenantID uuid.UUID, email string) (*domain.User, error) {
	var user domain.User
	err := r.db.Preload("Role.Permissions").
		Where("tenant_id = ? AND email = ? AND is_active = ?", tenantID, email, true).
		First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &user, err
}

func (r *userRepository) GetUserByID(id uuid.UUID) (*domain.User, error) {
	var user domain.User
	err := r.db.Preload("Role.Permissions").Preload("Tenant").
		Where("id = ? AND is_active = ?", id, true).
		First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &user, err
}

func (r *userRepository) ListUsersByTenant(tenantID uuid.UUID) ([]domain.User, error) {
	var users []domain.User
	err := r.db.Preload("Role").Where("tenant_id = ?", tenantID).Find(&users).Error
	return users, err
}

func (r *userRepository) UpdateUserStatus(id uuid.UUID, tenantID uuid.UUID, isActive bool) error {
	return r.db.Model(&domain.User{}).Where("id = ? AND tenant_id = ?", id, tenantID).Update("is_active", isActive).Error
}

func (r *userRepository) UpdateUser(user *domain.User) error {
	return r.db.Save(user).Error
}

func (r *userRepository) GetUserRawByID(id uuid.UUID) (*domain.User, error) {
	var user domain.User
	err := r.db.Where("id = ?", id).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &user, err
}
