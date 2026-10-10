package domain

import "github.com/google/uuid"

type Application struct {
	ID          uuid.UUID    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Code        string       `gorm:"size:50;uniqueIndex;not null" json:"code"` // ej: "inventory", "billing", "crm"
	Name        string       `gorm:"size:100;not null" json:"name"`
	Description string       `gorm:"size:255" json:"description"`
	Permissions []Permission `gorm:"foreignKey:ApplicationID" json:"permissions,omitempty"`
}

type Permission struct {
	ID            uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	ApplicationID uuid.UUID `gorm:"type:uuid;not null;index" json:"application_id"`
	Code          string    `gorm:"size:100;uniqueIndex;not null" json:"code"` // ej: "inventory:items:create"
	Description   string    `gorm:"size:255" json:"description"`
}
