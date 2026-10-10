package repository

import (
	"github.com/google/uuid"
	"gorm.io/gorm"

	"inventory/identity-service/internal/domain"
)

type PermissionRepository interface {
	CreateApplication(app *domain.Application) error
	CreatePermission(perm *domain.Permission) error
	AssignAppsToTenant(tenantID uuid.UUID, appIDs []uuid.UUID) error
	AssignPermissionsToRole(roleID uint, permIDs []uint) error
	ListApplications() ([]domain.Application, error)
	ListTenants() ([]domain.Tenant, error)
	UpdateTenantStatus(id uuid.UUID, isActive bool) error
	CreateRole(role *domain.Role) error
	ListRoles() ([]domain.Role, error)
	GetRoleByID(id uint) (*domain.Role, error)
	UpdateRole(role *domain.Role) error
}

type permissionRepository struct {
	db *gorm.DB
}

func NewPermissionRepository(db *gorm.DB) PermissionRepository {
	return &permissionRepository{db: db}
}

func (r *permissionRepository) CreateApplication(app *domain.Application) error {
	return r.db.Create(app).Error
}

func (r *permissionRepository) CreatePermission(perm *domain.Permission) error {
	return r.db.Create(perm).Error
}

func (r *permissionRepository) AssignAppsToTenant(tenantID uuid.UUID, appIDs []uuid.UUID) error {
	var tenant domain.Tenant
	if err := r.db.First(&tenant, "id = ?", tenantID).Error; err != nil {
		return err
	}

	var apps []domain.Application
	if err := r.db.Where("id IN ?", appIDs).Find(&apps).Error; err != nil {
		return err
	}

	return r.db.Model(&tenant).Association("Applications").Replace(apps)
}

func (r *permissionRepository) AssignPermissionsToRole(roleID uint, permIDs []uint) error {
	var role domain.Role
	if err := r.db.First(&role, "id = ?", roleID).Error; err != nil {
		return err
	}

	var perms []domain.Permission
	if err := r.db.Where("id IN ?", permIDs).Find(&perms).Error; err != nil {
		return err
	}

	return r.db.Model(&role).Association("Permissions").Replace(perms)
}

func (r *permissionRepository) ListApplications() ([]domain.Application, error) {
	var apps []domain.Application
	err := r.db.Preload("Permissions").Find(&apps).Error
	return apps, err
}

func (r *permissionRepository) ListTenants() ([]domain.Tenant, error) {
	var tenants []domain.Tenant
	err := r.db.Preload("Applications").Find(&tenants).Error
	return tenants, err
}

func (r *permissionRepository) UpdateTenantStatus(id uuid.UUID, isActive bool) error {
	return r.db.Model(&domain.Tenant{}).Where("id = ?", id).Update("is_active", isActive).Error
}

func (r *permissionRepository) CreateRole(role *domain.Role) error {
	return r.db.Create(role).Error
}

func (r *permissionRepository) ListRoles() ([]domain.Role, error) {
	var roles []domain.Role
	err := r.db.Preload("Permissions").Find(&roles).Error
	return roles, err
}

func (r *permissionRepository) GetRoleByID(id uint) (*domain.Role, error) {
	var role domain.Role
	err := r.db.Preload("Permissions").First(&role, id).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *permissionRepository) UpdateRole(role *domain.Role) error {
	return r.db.Save(role).Error
}
