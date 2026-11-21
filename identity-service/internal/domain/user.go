package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID           uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID     uuid.UUID      `gorm:"type:uuid;not null;index" json:"tenant_id"`
	Tenant       Tenant         `gorm:"foreignKey:TenantID;constraint:OnDelete:CASCADE" json:"tenant"`
	RoleID       uint           `gorm:"not null" json:"role_id"`
	Role         Role           `gorm:"foreignKey:RoleID" json:"role"`
	Email        string         `gorm:"size:150;not null;uniqueIndex:idx_tenant_email" json:"email"`
	PasswordHash string         `gorm:"size:255;not null" json:"-"`
	FullName     string         `gorm:"size:150;not null" json:"full_name"`
	IsActive     bool           `gorm:"default:true" json:"is_active"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}
