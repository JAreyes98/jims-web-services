package service

import (
	"github.com/google/uuid"

	"inventory/identity-service/internal/domain"
	"inventory/identity-service/internal/repository"
)

type CreateApplicationDTO struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type CreatePermissionDTO struct {
	ApplicationID uuid.UUID `json:"application_id"`
	Code          string    `json:"code"`
	Description   string    `json:"description"`
}

type AssignAppsToTenantDTO struct {
	TenantID       uuid.UUID   `json:"tenant_id"`
	ApplicationIDs []uuid.UUID `json:"application_ids"`
}

type AssignPermissionsToRoleDTO struct {
	RoleID        uint   `json:"role_id"`
	PermissionIDs []uint `json:"permission_ids"`
}

type CreateRoleDTO struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type UpdateRoleDTO struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type PermissionService interface {
	CreateApplication(dto CreateApplicationDTO) (*domain.Application, error)
	CreatePermission(dto CreatePermissionDTO) (*domain.Permission, error)
	AssignAppsToTenant(dto AssignAppsToTenantDTO) error
	AssignPermissionsToRole(dto AssignPermissionsToRoleDTO) error
	ListApplications() ([]domain.Application, error)
	ListTenants() ([]domain.Tenant, error)
	UpdateTenantStatus(tenantID uuid.UUID, isActive bool) error
	CreateRole(dto CreateRoleDTO) (*domain.Role, error)
	ListRoles() ([]domain.Role, error)
	GetRoleByID(id uint) (*domain.Role, error)
	UpdateRole(id uint, dto UpdateRoleDTO) (*domain.Role, error)
}

type permissionService struct {
	repo repository.PermissionRepository
}

func NewPermissionService(repo repository.PermissionRepository) PermissionService {
	return &permissionService{repo: repo}
}

func (s *permissionService) CreateApplication(dto CreateApplicationDTO) (*domain.Application, error) {
	app := &domain.Application{
		Code:        dto.Code,
		Name:        dto.Name,
		Description: dto.Description,
	}
	if err := s.repo.CreateApplication(app); err != nil {
		return nil, err
	}
	return app, nil
}

func (s *permissionService) CreatePermission(dto CreatePermissionDTO) (*domain.Permission, error) {
	perm := &domain.Permission{
		ApplicationID: dto.ApplicationID,
		Code:          dto.Code,
		Description:   dto.Description,
	}
	if err := s.repo.CreatePermission(perm); err != nil {
		return nil, err
	}
	return perm, nil
}

func (s *permissionService) AssignAppsToTenant(dto AssignAppsToTenantDTO) error {
	return s.repo.AssignAppsToTenant(dto.TenantID, dto.ApplicationIDs)
}

func (s *permissionService) AssignPermissionsToRole(dto AssignPermissionsToRoleDTO) error {
	return s.repo.AssignPermissionsToRole(dto.RoleID, dto.PermissionIDs)
}

func (s *permissionService) ListApplications() ([]domain.Application, error) {
	return s.repo.ListApplications()
}

func (s *permissionService) ListTenants() ([]domain.Tenant, error) {
	return s.repo.ListTenants()
}

func (s *permissionService) UpdateTenantStatus(tenantID uuid.UUID, isActive bool) error {
	return s.repo.UpdateTenantStatus(tenantID, isActive)
}

func (s *permissionService) CreateRole(dto CreateRoleDTO) (*domain.Role, error) {
	role := &domain.Role{
		Name:        domain.RoleName(dto.Name),
		Description: dto.Description,
	}
	if err := s.repo.CreateRole(role); err != nil {
		return nil, err
	}
	return role, nil
}

func (s *permissionService) ListRoles() ([]domain.Role, error) {
	return s.repo.ListRoles()
}

func (s *permissionService) GetRoleByID(id uint) (*domain.Role, error) {
	return s.repo.GetRoleByID(id)
}

func (s *permissionService) UpdateRole(id uint, dto UpdateRoleDTO) (*domain.Role, error) {
	role, err := s.repo.GetRoleByID(id)
	if err != nil {
		return nil, err
	}

	role.Name = domain.RoleName(dto.Name)
	role.Description = dto.Description

	if err := s.repo.UpdateRole(role); err != nil {
		return nil, err
	}
	return role, nil
}
