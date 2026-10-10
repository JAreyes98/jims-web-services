package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Tenant struct {
	ID           uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Name         string         `gorm:"size:100;not null" json:"name"`
	Slug         string         `gorm:"size:100;uniqueIndex;not null" json:"slug"`
	IsActive     bool           `gorm:"default:true" json:"is_active"`
	Applications []Application  `gorm:"many2many:tenant_applications;" json:"applications,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}
