package domain

import (
	"errors"

	"github.com/google/uuid"
)

// Pagination contiene los parámetros genéricos para la paginación de consultas
type Pagination struct {
	Page     int `json:"page" form:"page"`
	PageSize int `json:"page_size" form:"page_size"`
}

func (p *Pagination) GetOffset() int {
	if p.Page <= 0 {
		p.Page = 1
	}
	if p.PageSize <= 0 || p.PageSize > 100 {
		p.PageSize = 20
	}
	return (p.Page - 1) * p.PageSize
}

func (p *Pagination) GetLimit() int {
	if p.PageSize <= 0 || p.PageSize > 100 {
		p.PageSize = 20
	}
	return p.PageSize
}

// WarehouseFilter define las opciones para listar y buscar almacenes
type WarehouseFilter struct {
	TenantID      uuid.UUID      `json:"tenant_id"`
	Search        *string        `json:"search,omitempty" form:"search"` // Búsqueda por código o nombre
	Code          *string        `json:"code,omitempty" form:"code"`
	IsActive      *bool          `json:"is_active,omitempty" form:"is_active"`
	CostingMethod *CostingMethod `json:"costing_method,omitempty" form:"costing_method"`
	Pagination
}

// BinFilter define las opciones para consultar la distribución física (posiciones/bins)
type BinFilter struct {
	TenantID    uuid.UUID  `json:"tenant_id"`
	WarehouseID *uuid.UUID `json:"warehouse_id,omitempty" form:"warehouse_id"`
	ZoneID      *uuid.UUID `json:"zone_id,omitempty" form:"zone_id"`
	Code        *string    `json:"code,omitempty" form:"code"`
	Aisle       *string    `json:"aisle,omitempty" form:"aisle"`
	Rack        *string    `json:"rack,omitempty" form:"rack"`
	Level       *string    `json:"level,omitempty" form:"level"`
	IsPickable  *bool      `json:"is_pickable,omitempty" form:"is_pickable"`
	IsActive    *bool      `json:"is_active,omitempty" form:"is_active"`
	Pagination
}

// StockFilter estructurado para consultas complejas de inventario
type StockFilter struct {
	TenantID    uuid.UUID  `json:"tenant_id"`
	WarehouseID *uuid.UUID `json:"warehouse_id,omitempty" form:"warehouse_id"`
	ZoneID      *uuid.UUID `json:"zone_id,omitempty" form:"zone_id"`
	BinID       *uuid.UUID `json:"bin_id,omitempty" form:"bin_id"`
	ProductID   *uuid.UUID `json:"product_id,omitempty" form:"product_id"`
	LotNumber   *string    `json:"lot_number,omitempty" form:"lot_number"`
	HasStock    *bool      `json:"has_stock,omitempty" form:"has_stock"`     // cantidad > 0
	HasDamaged  *bool      `json:"has_damaged,omitempty" form:"has_damaged"` // dañados > 0
	NearExpiry  *int       `json:"near_expiry,omitempty" form:"near_expiry"` // En días (ej. próximos a vencer en 30 días)
	Pagination
}

// LedgerFilter para auditar el historial de movimientos de inventario (Kardex)
type LedgerFilter struct {
	TenantID      uuid.UUID  `json:"tenant_id"`
	WarehouseID   *uuid.UUID `json:"warehouse_id,omitempty" form:"warehouse_id"`
	ProductID     *uuid.UUID `json:"product_id,omitempty" form:"product_id"`
	BinID         *uuid.UUID `json:"bin_id,omitempty" form:"bin_id"`
	MovementType  *string    `json:"movement_type,omitempty" form:"movement_type"`   // IN, OUT, TRANSFER, ADJUSTMENT
	ReferenceType *string    `json:"reference_type,omitempty" form:"reference_type"` // PURCHASE_ORDER, SALES_ORDER, etc.
	StartDate     *string    `json:"start_date,omitempty" form:"start_date"`         // ISO8601
	EndDate       *string    `json:"end_date,omitempty" form:"end_date"`             // ISO8601
	Pagination
}

// TransferFilter define los criterios para listar y consultar transferencias de inventario
type TransferFilter struct {
	TenantID    uuid.UUID       `json:"tenant_id"`
	ProductID   *uuid.UUID      `json:"product_id,omitempty" form:"product_id"`
	SourceBinID *uuid.UUID      `json:"source_bin_id,omitempty" form:"source_bin_id"`
	DestBinID   *uuid.UUID      `json:"dest_bin_id,omitempty" form:"dest_bin_id"`
	Status      *TransferStatus `json:"status,omitempty" form:"status"`
	StartDate   *string         `json:"start_date,omitempty" form:"start_date"` // ISO8601
	EndDate     *string         `json:"end_date,omitempty" form:"end_date"`     // ISO8601
	Pagination
}

type UpdateWarehouseRequest struct {
	Code          string        `json:"code" validate:"required,max=20"`
	Name          JSONMap       `json:"name" validate:"required"`
	Address       JSONData      `json:"address"`
	CostingMethod CostingMethod `json:"costing_method" validate:"required,oneof=FIFO LIFO WAC"`
	IsActive      *bool         `json:"is_active"`
}

func (r *UpdateWarehouseRequest) Validate() error {
	if r.Code == "" {
		return errors.New("warehouse code is required")
	}
	return nil
}
