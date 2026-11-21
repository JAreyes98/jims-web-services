package service

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"inventory/identity-service/internal/domain"
	"inventory/identity-service/internal/repository"
)

type RegisterTenantDTO struct {
	TenantName string `json:"tenant_name"`
	TenantSlug string `json:"tenant_slug"`
	FullName   string `json:"full_name"`
	Email      string `json:"email"`
	Password   string `json:"password"`
}

type LoginDTO struct {
	TenantSlug string `json:"tenant_slug"`
	Email      string `json:"email"`
	Password   string `json:"password"`
}

type AuthResponse struct {
	Token string      `json:"token"`
	User  domain.User `json:"user"`
}

type CreateUserDTO struct {
	TenantID uuid.UUID `json:"tenant_id"`
	RoleID   uint      `json:"role_id"`
	FullName string    `json:"full_name"`
	Email    string    `json:"email"`
	Password string    `json:"password"`
}

type JWTClaims struct {
	UserID      uuid.UUID `json:"user_id"`
	TenantID    uuid.UUID `json:"tenant_id"`
	Role        string    `json:"role"`
	AllowedApps []string  `json:"allowed_apps"` // ej: ["inventory", "billing"]
	Permissions []string  `json:"permissions"`  // ej: ["inventory:read", "billing:write"]
	jwt.RegisteredClaims
}

type UpdateUserStatusDTO struct {
	UserID   uuid.UUID `json:"user_id"`
	TenantID uuid.UUID `json:"tenant_id"`
	IsActive bool      `json:"is_active"`
}

type UpdateUserDTO struct {
	UserID   uuid.UUID `json:"user_id"`
	TenantID uuid.UUID `json:"tenant_id"`
	FullName string    `json:"full_name"`
	RoleID   uint      `json:"role_id"`
	Password string    `json:"password,omitempty"`
}

type AuthService interface {
	RegisterTenant(dto RegisterTenantDTO) (*AuthResponse, error)
	CreateUser(dto CreateUserDTO) (*domain.User, error)
	Login(dto LoginDTO) (*AuthResponse, error)
	GetUserInfo(userID uuid.UUID) (*domain.User, error)
	ListUsersByTenant(tenantID uuid.UUID) ([]domain.User, error)
	UpdateUserStatus(dto UpdateUserStatusDTO) error
	UpdateUser(dto UpdateUserDTO) (*domain.User, error)
}

type authService struct {
	repo      repository.UserRepository
	jwtSecret []byte
}

func NewAuthService(repo repository.UserRepository, jwtSecret string) AuthService {
	return &authService{
		repo:      repo,
		jwtSecret: []byte(jwtSecret),
	}
}

func (s *authService) RegisterTenant(dto RegisterTenantDTO) (*AuthResponse, error) {
	existingTenant, err := s.repo.GetTenantBySlug(dto.TenantSlug)
	if err != nil {
		return nil, err
	}
	if existingTenant != nil {
		return nil, errors.New("tenant slug already exists")
	}

	tenant := &domain.Tenant{
		Name:     dto.TenantName,
		Slug:     dto.TenantSlug,
		IsActive: true,
	}

	if err := s.repo.CreateTenant(tenant); err != nil {
		return nil, err
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(dto.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &domain.User{
		TenantID:     tenant.ID,
		RoleID:       1, // Admin role
		Email:        dto.Email,
		PasswordHash: string(hashedPassword),
		FullName:     dto.FullName,
		IsActive:     true,
	}

	if err := s.repo.CreateUser(user); err != nil {
		return nil, err
	}

	return s.Login(LoginDTO{
		TenantSlug: dto.TenantSlug,
		Email:      dto.Email,
		Password:   dto.Password,
	})
}

func (s *authService) CreateUser(dto CreateUserDTO) (*domain.User, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(dto.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &domain.User{
		TenantID:     dto.TenantID,
		RoleID:       dto.RoleID,
		Email:        dto.Email,
		PasswordHash: string(hashedPassword),
		FullName:     dto.FullName,
		IsActive:     true,
	}

	if err := s.repo.CreateUser(user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *authService) Login(dto LoginDTO) (*AuthResponse, error) {
	tenant, err := s.repo.GetTenantBySlug(dto.TenantSlug)
	if err != nil || tenant == nil {
		return nil, errors.New("invalid tenant or credentials")
	}

	user, err := s.repo.GetUserWithPermissions(tenant.ID, dto.Email)
	if err != nil || user == nil {
		return nil, errors.New("invalid tenant or credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(dto.Password)); err != nil {
		return nil, errors.New("invalid tenant or credentials")
	}

	apps, err := s.repo.GetTenantApplications(tenant.ID)
	if err != nil {
		return nil, err
	}

	appCodes := make([]string, 0, len(apps))
	for _, app := range apps {
		appCodes = append(appCodes, app.Code)
	}

	permCodes := make([]string, 0, len(user.Role.Permissions))
	for _, perm := range user.Role.Permissions {
		permCodes = append(permCodes, perm.Code)
	}

	token, err := s.generateJWT(user, appCodes, permCodes)
	if err != nil {
		return nil, err
	}

	return &AuthResponse{
		Token: token,
		User:  *user,
	}, nil
}

func (s *authService) generateJWT(user *domain.User, apps []string, permissions []string) (string, error) {
	claims := JWTClaims{
		UserID:      user.ID,
		TenantID:    user.TenantID,
		Role:        string(user.Role.Name),
		AllowedApps: apps,
		Permissions: permissions,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.jwtSecret)
}

func (s *authService) ListUsersByTenant(tenantID uuid.UUID) ([]domain.User, error) {
	return s.repo.ListUsersByTenant(tenantID)
}

func (s *authService) UpdateUserStatus(dto UpdateUserStatusDTO) error {
	return s.repo.UpdateUserStatus(dto.UserID, dto.TenantID, dto.IsActive)
}

func (s *authService) GetUserInfo(userID uuid.UUID) (*domain.User, error) {
	return s.repo.GetUserByID(userID)
}

func (s *authService) UpdateUser(dto UpdateUserDTO) (*domain.User, error) {
	user, err := s.repo.GetUserRawByID(dto.UserID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("user not found")
	}

	user.FullName = dto.FullName
	user.RoleID = dto.RoleID

	if dto.Password != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(dto.Password), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		user.PasswordHash = string(hashedPassword)
	}

	if err := s.repo.UpdateUser(user); err != nil {
		return nil, err
	}

	// Opcional: Si necesitas que el JSON devuelva también la relación de rol cargada en la tabla,
	// puedes hacer un Preload o recargar el usuario con su rol antes de retornarlo.
	// Ej: s.repo.GetUserByID(user.ID)

	return user, nil
}
