package domain

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/lib/pq"
)

type JSONStringMap map[string]string

func (m JSONStringMap) Value() (driver.Value, error) {
	if m == nil {
		return nil, nil
	}
	return json.Marshal(m)
}

func (m *JSONStringMap) Scan(value interface{}) error {
	if value == nil {
		*m = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("type assertion to []byte failed")
	}
	return json.Unmarshal(bytes, m)
}

type JSONMap map[string]interface{}

func (m JSONMap) Value() (driver.Value, error) {
	if m == nil {
		return nil, nil
	}
	return json.Marshal(m)
}

func (m *JSONMap) Scan(value interface{}) error {
	if value == nil {
		*m = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("type assertion to []byte failed")
	}
	return json.Unmarshal(bytes, m)
}

type JWTClaims struct {
	UserID   uuid.UUID `json:"user_id"`
	TenantID uuid.UUID `json:"tenant_id"`
	Role     string    `json:"role"`
	jwt.RegisteredClaims
}

type Category struct {
	ID        uuid.UUID     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID  uuid.UUID     `gorm:"type:uuid;index;not null" json:"tenant_id"`
	ParentID  *uuid.UUID    `gorm:"type:uuid;index" json:"parent_id,omitempty"`
	Parent    *Category     `gorm:"foreignKey:ParentID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"parent,omitempty"`
	Name      JSONStringMap `gorm:"type:jsonb;not null" json:"name"`
	Slug      string        `gorm:"type:varchar(100);uniqueIndex:idx_tenant_slug;not null" json:"slug"`
	CreatedAt time.Time     `gorm:"autoCreateTime" json:"created_at"`
}

type Product struct {
	ID            uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID      uuid.UUID      `gorm:"type:uuid;index;not null" json:"tenant_id"`
	CategoryID    *uuid.UUID     `gorm:"type:uuid;index" json:"category_id,omitempty"`
	Category      *Category      `gorm:"foreignKey:CategoryID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"category,omitempty"`
	SKU           string         `gorm:"type:varchar(100);uniqueIndex:idx_tenant_sku;not null" json:"sku"`
	Barcode       string         `gorm:"type:varchar(100);index" json:"barcode,omitempty"`
	Name          JSONStringMap  `gorm:"type:jsonb;not null" json:"name"`
	Description   JSONStringMap  `gorm:"type:jsonb" json:"description"`
	UnitOfMeasure string         `gorm:"type:varchar(50);default:'unit'" json:"unit_of_measure"`
	ImageURLs     pq.StringArray `gorm:"type:text[]" json:"image_urls"`
	Metadata      JSONMap        `gorm:"type:jsonb" json:"metadata"`
	IsActive      bool           `gorm:"default:true;not null" json:"is_active"`
	CreatedAt     time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt     time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
}

type Tenant struct {
	ID       uint   `json:"id"`
	Name     string `json:"name"`
	Slug     string `json:"slug"`
	IsActive bool   `json:"is_active"`
}

type Role struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type UserResponse struct {
	ID       uuid.UUID `json:"id"`
	TenantID uuid.UUID `json:"tenant_id"`
	RoleID   uint      `json:"role_id"`
	Role     Role      `json:"role"`
	Email    string    `json:"email"`
	FullName string    `json:"full_name"`
	Tenant   Tenant    `json:"tenant"`
	IsActive bool      `json:"is_active"`
}
