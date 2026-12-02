package domain

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInsufficientStock = errors.New("insufficient available stock")
	ErrInvalidQuantity   = errors.New("quantity must be greater than zero")
	ErrTransferState     = errors.New("invalid transfer status transition")
)

type JSONMap map[string]string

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
		return fmt.Errorf("failed to unmarshal JSONMap: %v", value)
	}
	return json.Unmarshal(bytes, m)
}

type JSONData map[string]any

func (m JSONData) Value() (driver.Value, error) {
	if m == nil {
		return nil, nil
	}
	return json.Marshal(m)
}

func (m *JSONData) Scan(value interface{}) error {
	if value == nil {
		*m = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("failed to unmarshal JSONData: %v", value)
	}
	return json.Unmarshal(bytes, m)
}

type CostingMethod string

const (
	CostingFIFO CostingMethod = "FIFO"
	CostingLIFO CostingMethod = "LIFO"
	CostingWAC  CostingMethod = "WAC"
)

type StockStatus string

const (
	StockAvailable  StockStatus = "available"
	StockReserved   StockStatus = "reserved"
	StockQuarantine StockStatus = "quarantine"
	StockDamaged    StockStatus = "damaged"
)

type AdjustmentType string

const (
	AdjCycleCount  AdjustmentType = "cycle_count"
	AdjDamage      AdjustmentType = "damage"
	AdjLossShrink  AdjustmentType = "shrinkage"
	AdjFound       AdjustmentType = "found_stock"
	AdjCorrection  AdjustmentType = "correction"
	AdjInitialLoad AdjustmentType = "initial_load"
)

type Warehouse struct {
	ID            uuid.UUID     `db:"id" json:"id" gorm:"type:uuid;primaryKey"`
	TenantID      uuid.UUID     `db:"tenant_id" json:"tenant_id" gorm:"type:uuid;not null;index"`
	Code          string        `db:"code" json:"code" gorm:"type:varchar(20);not null"`
	Name          JSONMap       `db:"name" json:"name" gorm:"type:jsonb;not null"`
	Address       JSONData      `db:"address" json:"address" gorm:"type:jsonb"`
	CostingMethod CostingMethod `db:"costing_method" json:"costing_method" gorm:"type:varchar(10);not null"`
	IsActive      bool          `db:"is_active" json:"is_active" gorm:"default:true"`
	CreatedAt     time.Time     `db:"created_at" json:"created_at"`
	UpdatedAt     time.Time     `db:"updated_at" json:"updated_at"`
}

type Zone struct {
	ID          uuid.UUID `db:"id" json:"id" gorm:"type:uuid;primaryKey"`
	WarehouseID uuid.UUID `db:"warehouse_id" json:"warehouse_id" gorm:"type:uuid;not null;index"`
	TenantID    uuid.UUID `db:"tenant_id" json:"tenant_id" gorm:"type:uuid;not null;index"`
	Code        string    `db:"code" json:"code" gorm:"type:varchar(20);not null"`
	Name        string    `db:"name" json:"name" gorm:"type:varchar(100);not null"`
	Type        string    `db:"type" json:"type" gorm:"type:varchar(50);not null"`
	Description string    `db:"description" json:"description,omitempty" gorm:"type:varchar(255)"`
	IsActive    bool      `db:"is_active" json:"is_active" gorm:"default:true"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
}

type Bin struct {
	ID          uuid.UUID  `db:"id" json:"id" gorm:"type:uuid;primaryKey"`
	WarehouseID uuid.UUID  `db:"warehouse_id" json:"warehouse_id" gorm:"type:uuid;not null;index"`
	ZoneID      uuid.UUID  `db:"zone_id" json:"zone_id" gorm:"type:uuid;not null;index"`
	TenantID    uuid.UUID  `db:"tenant_id" json:"tenant_id" gorm:"type:uuid;not null;index"`
	Code        string     `db:"code" json:"code" gorm:"type:varchar(30);not null"`
	Aisle       string     `db:"aisle" json:"aisle,omitempty" gorm:"type:varchar(10)"`
	Rack        string     `db:"rack" json:"rack,omitempty" gorm:"type:varchar(10)"`
	Level       string     `db:"level" json:"level,omitempty" gorm:"type:varchar(10)"`
	MaxWeightKG float64    `db:"max_weight_kg" json:"max_weight_kg,omitempty" gorm:"type:numeric"`
	MaxVolumeM3 float64    `db:"max_volume_m3" json:"max_volume_m3,omitempty" gorm:"type:numeric"`
	IsPickable  bool       `db:"is_pickable" json:"is_pickable" gorm:"default:true"`
	IsActive    bool       `db:"is_active" json:"is_active" gorm:"default:true"`
	CreatedAt   time.Time  `db:"created_at" json:"created_at"`
	Warehouse   *Warehouse `json:"warehouse,omitempty" gorm:"foreignKey:WarehouseID;references:ID"`
}

type StockLevel struct {
	ID           uuid.UUID  `db:"id" json:"id" gorm:"type:uuid;primaryKey"`
	TenantID     uuid.UUID  `db:"tenant_id" json:"tenant_id" gorm:"type:uuid;not null;index"`
	WarehouseID  uuid.UUID  `db:"warehouse_id" json:"warehouse_id" gorm:"type:uuid;not null;index"`
	ProductID    uuid.UUID  `db:"product_id" json:"product_id" gorm:"type:uuid;not null;index"`
	BinID        uuid.UUID  `db:"bin_id" json:"bin_id" gorm:"type:uuid;not null;index"`
	Bin          *Bin       `json:"bin,omitempty" gorm:"foreignKey:BinID;references:ID"`
	LotNumber    string     `db:"lot_number" json:"lot_number,omitempty" gorm:"type:varchar(50)"`
	SerialNumber string     `db:"serial_number" json:"serial_number,omitempty" gorm:"type:varchar(100)"`
	ExpiryDate   *time.Time `db:"expiry_date" json:"expiry_date,omitempty"`
	Quantity     float64    `db:"quantity" json:"quantity" gorm:"type:numeric;default:0"`
	Reserved     float64    `db:"reserved" json:"reserved" gorm:"type:numeric;default:0"`
	Quarantine   float64    `db:"quarantine" json:"quarantine" gorm:"type:numeric;default:0"`
	Damaged      float64    `db:"damaged" json:"damaged" gorm:"type:numeric;default:0"`
	Available    float64    `json:"available" gorm:"-"`
	UnitCost     float64    `db:"unit_cost" json:"unit_cost" gorm:"type:numeric;default:0"`
	UpdatedAt    time.Time  `db:"updated_at" json:"updated_at"`
}

func (s *StockLevel) ComputeAvailable() {
	s.Available = s.Quantity - s.Reserved - s.Quarantine - s.Damaged
	if s.Available < 0 {
		s.Available = 0
	}
}

type StockAdjustment struct {
	ID           uuid.UUID      `db:"id" json:"id" gorm:"type:uuid;primaryKey"`
	TenantID     uuid.UUID      `db:"tenant_id" json:"tenant_id" gorm:"type:uuid;not null;index"`
	StockID      uuid.UUID      `db:"stock_id" json:"stock_id" gorm:"type:uuid;not null;index"`
	ProductID    uuid.UUID      `db:"product_id" json:"product_id" gorm:"type:uuid;not null"`
	BinID        uuid.UUID      `db:"bin_id" json:"bin_id" gorm:"type:uuid;not null"`
	Type         AdjustmentType `db:"type" json:"type" gorm:"type:varchar(30);not null"`
	QtyBefore    float64        `db:"qty_before" json:"qty_before" gorm:"type:numeric;not null"`
	QtyAdjusted  float64        `db:"qty_adjusted" json:"qty_adjusted" gorm:"type:numeric;not null"`
	QtyAfter     float64        `db:"qty_after" json:"qty_after" gorm:"type:numeric;not null"`
	UnitCost     float64        `db:"unit_cost" json:"unit_cost" gorm:"type:numeric;not null"`
	TotalValue   float64        `db:"total_value" json:"total_value" gorm:"type:numeric;not null"`
	Reason       string         `db:"reason" json:"reason" gorm:"type:text;not null"`
	RevertedFrom *uuid.UUID     `db:"reverted_from" json:"reverted_from,omitempty" gorm:"type:uuid"`
	PerformedBy  uuid.UUID      `db:"performed_by" json:"performed_by" gorm:"type:uuid;not null"`
	CreatedAt    time.Time      `db:"created_at" json:"created_at"`
}

type TransferStatus string

const (
	TransferPending   TransferStatus = "pending"
	TransferInTransit TransferStatus = "in_transit"
	TransferArrived   TransferStatus = "arrived"
	TransferCancelled TransferStatus = "cancelled"
	TransferReverted  TransferStatus = "reverted"
)

type TransferLog struct {
	ID          uuid.UUID      `db:"id" json:"id" gorm:"type:uuid;primaryKey"`
	TenantID    uuid.UUID      `db:"tenant_id" json:"tenant_id" gorm:"type:uuid;not null;index"`
	ProductID   uuid.UUID      `db:"product_id" json:"product_id" gorm:"type:uuid;not null;index"`
	SourceBinID uuid.UUID      `db:"source_bin_id" json:"source_bin_id" gorm:"type:uuid;not null"`
	DestBinID   uuid.UUID      `db:"dest_bin_id" json:"dest_bin_id" gorm:"type:uuid;not null"`
	Quantity    float64        `db:"quantity" json:"quantity" gorm:"type:numeric;not null"`
	LotNumber   string         `db:"lot_number" json:"lot_number,omitempty" gorm:"type:varchar(50)"`
	Status      TransferStatus `db:"status" json:"status" gorm:"type:varchar(20);not null"`
	InitiatedBy uuid.UUID      `db:"initiated_by" json:"initiated_by" gorm:"type:uuid;not null"`
	ConfirmedBy *uuid.UUID     `db:"confirmed_by" json:"confirmed_by,omitempty" gorm:"type:uuid"`
	DepartedAt  *time.Time     `db:"departed_at" json:"departed_at,omitempty"`
	ArrivedAt   *time.Time     `db:"arrived_at" json:"arrived_at,omitempty"`
	Metadata    JSONData       `db:"metadata" json:"metadata" gorm:"type:jsonb"`
	CreatedAt   time.Time      `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time      `db:"updated_at" json:"updated_at"`
}

type InventoryLedger struct {
	ID            uuid.UUID `db:"id" json:"id" gorm:"type:uuid;primaryKey"`
	TenantID      uuid.UUID `db:"tenant_id" json:"tenant_id" gorm:"type:uuid;not null;index"`
	WarehouseID   uuid.UUID `db:"warehouse_id" json:"warehouse_id" gorm:"type:uuid;not null;index"`
	BinID         uuid.UUID `db:"bin_id" json:"bin_id" gorm:"type:uuid;not null"`
	ProductID     uuid.UUID `db:"product_id" json:"product_id" gorm:"type:uuid;not null;index"`
	LotNumber     string    `db:"lot_number" json:"lot_number,omitempty" gorm:"type:varchar(50)"`
	MovementType  string    `db:"movement_type" json:"movement_type" gorm:"type:varchar(50);not null"`
	ReferenceType string    `db:"reference_type" json:"reference_type" gorm:"type:varchar(50);not null"`
	ReferenceID   uuid.UUID `db:"reference_id" json:"reference_id" gorm:"type:uuid;not null"`
	QtyChange     float64   `db:"qty_change" json:"qty_change" gorm:"type:numeric;not null"`
	NewQty        float64   `db:"new_qty" json:"new_qty" gorm:"type:numeric;not null"`
	UnitCost      float64   `db:"unit_cost" json:"unit_cost" gorm:"type:numeric;not null"`
	TotalCost     float64   `db:"total_cost" json:"total_cost" gorm:"type:numeric;not null"`
	CreatedBy     uuid.UUID `db:"created_by" json:"created_by" gorm:"type:uuid;not null"`
	CreatedAt     time.Time `db:"created_at" json:"created_at"`
}

// --- DTOs y Requests ---

type CreateWarehouseRequest struct {
	Code          string        `json:"code" validate:"required,max=20"`
	Name          JSONMap       `json:"name" validate:"required"`
	Address       JSONData      `json:"address"`
	CostingMethod CostingMethod `json:"costing_method" validate:"required,oneof=FIFO LIFO WAC"`
}

type CreateZoneRequest struct {
	WarehouseID string `json:"warehouse_id" validate:"required,uuid"`
	Code        string `json:"code" validate:"required,alphanum,min=2,max=20"`
	Name        string `json:"name" validate:"required,min=3,max=100"`
	Description string `json:"description,omitempty" validate:"max=255"`
}

func (r *CreateZoneRequest) Validate() error {
	if _, err := uuid.Parse(r.WarehouseID); err != nil {
		return errors.New("invalid warehouse_id format")
	}
	if r.Code == "" || r.Name == "" {
		return errors.New("code and name are required fields")
	}
	return nil
}

type CreateBinRequest struct {
	WarehouseID string `json:"warehouse_id" validate:"required,uuid"`
	Code        string `json:"code" validate:"required,min=2,max=30"`
	Aisle       string `json:"aisle,omitempty" validate:"max=10"`
	Rack        string `json:"rack,omitempty" validate:"max=10"`
	Level       string `json:"level,omitempty" validate:"max=10"`
}

func (r *CreateBinRequest) Validate() error {
	if _, err := uuid.Parse(r.WarehouseID); err != nil {
		return errors.New("invalid warehouse_id format")
	}
	if r.Code == "" {
		return errors.New("bin code is required")
	}
	return nil
}

type AdjustStockRequest struct {
	StockID     string         `json:"stock_id" validate:"required,uuid"`
	Type        AdjustmentType `json:"type" validate:"required"`
	QtyAdjusted float64        `json:"qty_adjusted" validate:"required"`
	UnitCost    float64        `json:"unit_cost" validate:"gte=0"`
	Reason      string         `json:"reason" validate:"required,min=5"`
}

func (r *AdjustStockRequest) Validate() error {
	if _, err := uuid.Parse(r.StockID); err != nil {
		return errors.New("invalid stock_id format")
	}
	if r.QtyAdjusted == 0 {
		return errors.New("qty_adjusted cannot be zero")
	}
	if len(r.Reason) < 5 {
		return errors.New("reason must be at least 5 characters")
	}
	return nil
}

type RevertAdjustmentRequest struct {
	AdjustmentID string `json:"adjustment_id" validate:"required,uuid"`
	Reason       string `json:"reason" validate:"required,min=5"`
}

func (r *RevertAdjustmentRequest) Validate() error {
	if _, err := uuid.Parse(r.AdjustmentID); err != nil {
		return errors.New("invalid adjustment_id format")
	}
	if len(r.Reason) < 5 {
		return errors.New("reason must be at least 5 characters")
	}
	return nil
}

type InitiateTransferRequest struct {
	ProductID   string   `json:"product_id" validate:"required,uuid"`
	SourceBinID string   `json:"source_bin_id" validate:"required,uuid"`
	DestBinID   string   `json:"dest_bin_id" validate:"required,uuid"`
	Quantity    float64  `json:"quantity" validate:"required,gt=0"`
	Metadata    JSONData `json:"metadata,omitempty"`
}

func (r *InitiateTransferRequest) Validate() error {
	if _, err := uuid.Parse(r.ProductID); err != nil {
		return errors.New("invalid product_id format")
	}
	if _, err := uuid.Parse(r.SourceBinID); err != nil {
		return errors.New("invalid source_bin_id format")
	}
	if _, err := uuid.Parse(r.DestBinID); err != nil {
		return errors.New("invalid dest_bin_id format")
	}
	if r.SourceBinID == r.DestBinID {
		return errors.New("source_bin_id and dest_bin_id must be different")
	}
	if r.Quantity <= 0 {
		return errors.New("quantity must be greater than zero")
	}
	return nil
}

type RevertTransferRequest struct {
	TransferID string `json:"transfer_id" validate:"required,uuid"`
	Reason     string `json:"reason" validate:"required,min=5,max=255"`
}

func (r *RevertTransferRequest) Validate() error {
	if _, err := uuid.Parse(r.TransferID); err != nil {
		return errors.New("invalid transfer_id format")
	}
	if r.Reason == "" {
		return errors.New("reason is required to revert a transfer")
	}
	return nil
}

type CreateAdjustmentRequest struct {
	StockID     string         `json:"stock_id" validate:"omitempty,uuid"`
	ProductID   string         `json:"product_id,omitempty" validate:"omitempty,uuid"`
	BinID       string         `json:"bin_id,omitempty" validate:"omitempty,uuid"`
	Type        AdjustmentType `json:"type" validate:"required"`
	QtyAdjusted float64        `json:"qty_adjusted" validate:"required"`
	UnitCost    float64        `json:"unit_cost" validate:"gte=0"`
	Reason      string         `json:"reason" validate:"required,min=5"`
}

func (r *CreateAdjustmentRequest) Validate() error {
	if r.StockID != "" {
		if _, err := uuid.Parse(r.StockID); err != nil {
			return errors.New("invalid stock_id format")
		}
	} else {
		if r.ProductID == "" || r.BinID == "" {
			return errors.New("must provide either stock_id OR both product_id and bin_id")
		}
		if _, err := uuid.Parse(r.ProductID); err != nil {
			return errors.New("invalid product_id format")
		}
		if _, err := uuid.Parse(r.BinID); err != nil {
			return errors.New("invalid bin_id format")
		}
	}

	if r.QtyAdjusted == 0 {
		return errors.New("qty_adjusted cannot be zero")
	}
	if len(r.Reason) < 5 {
		return errors.New("reason must be at least 5 characters")
	}
	return nil
}

/**
* Identity Models
**/

type TenantSummary struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	Slug string    `json:"slug"`
}

type RoleSummary struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

type UserResponse struct {
	ID       uuid.UUID     `json:"id"`
	TenantID uuid.UUID     `json:"tenant_id"`
	Tenant   TenantSummary `json:"tenant"`
	RoleID   uint          `json:"role_id"`
	Role     RoleSummary   `json:"role"`
	Email    string        `json:"email"`
	FullName string        `json:"full_name"`
	IsActive bool          `json:"is_active"`
}

type InventoryUseCase interface {
	// Warehouses
	CreateWarehouse(ctx context.Context, tenantID uuid.UUID, req CreateWarehouseRequest) (*Warehouse, error)
	GetWarehouseByID(ctx context.Context, tenantID, id uuid.UUID) (*Warehouse, error)
	ListWarehouses(ctx context.Context, tenantID uuid.UUID) ([]*Warehouse, error)

	// Zones & Bins
	CreateZone(ctx context.Context, tenantID uuid.UUID, req CreateZoneRequest) (*Zone, error)
	CreateBin(ctx context.Context, tenantID uuid.UUID, req CreateBinRequest) (*Bin, error)
	UpdateBin(ctx context.Context, tenantID uuid.UUID, binID uuid.UUID, req CreateBinRequest) (*Bin, error)
	ListBins(ctx context.Context, tenantID, zoneID uuid.UUID) ([]*Bin, error)
	GetZoneByID(ctx context.Context, tenantID, id uuid.UUID) (*Zone, error)
	ListZones(ctx context.Context, tenantID, warehouseID uuid.UUID) ([]*Zone, error)
	GetBinByID(ctx context.Context, tenantID, id uuid.UUID) (*Bin, error)

	// Stock
	ListStock(ctx context.Context, tenantID, warehouseID uuid.UUID) ([]*StockLevel, error)
	GetStockByID(ctx context.Context, tenantID, stockID uuid.UUID) (*StockLevel, error)

	// Adjustments
	CreateAdjustment(ctx context.Context, tenantID, userID uuid.UUID, req CreateAdjustmentRequest) (*StockAdjustment, error)
	RevertAdjustment(ctx context.Context, tenantID, userID uuid.UUID, req RevertAdjustmentRequest) error

	// Transfers
	InitiateTransfer(ctx context.Context, tenantID, userID uuid.UUID, req InitiateTransferRequest) (*TransferLog, error)
	ConfirmTransfer(ctx context.Context, tenantID, userID, transferID uuid.UUID) error
	RevertTransfer(ctx context.Context, tenantID, userID uuid.UUID, req RevertTransferRequest) error
	GetTransferByID(ctx context.Context, tenantID, transferID uuid.UUID) (*TransferLog, error)
	ListTransfers(ctx context.Context, filter TransferFilter) ([]*TransferLog, int64, error)

	UpdateWarehouse(ctx context.Context, tenantID, warehouseID uuid.UUID, req UpdateWarehouseRequest) (*Warehouse, error)
}
