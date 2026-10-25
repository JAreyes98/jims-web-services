package repository

import (
	"context"

	"warehouse-service/internal/domain"

	"github.com/google/uuid"
)

// UnitOfWork define el contrato para ejecutar múltiples operaciones dentro de una misma transacción SQL
type UnitOfWork interface {
	ExecTx(ctx context.Context, fn func(r *Repositories) error) error
}

// Repositories agrupa todos los repositorios disponibles dentro de una transacción
type Repositories struct {
	Warehouse  WarehouseRepository
	Zone       ZoneRepository
	Bin        BinRepository
	Stock      StockRepository
	Ledger     LedgerRepository
	Adjustment StockAdjustmentRepository
	Transfer   TransferRepository
}

type WarehouseRepository interface {
	Create(ctx context.Context, w *domain.Warehouse) error
	GetByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.Warehouse, error)
	GetByCode(ctx context.Context, tenantID uuid.UUID, code string) (*domain.Warehouse, error)
	List(ctx context.Context, filter domain.WarehouseFilter) ([]domain.Warehouse, int64, error)
	Update(ctx context.Context, w *domain.Warehouse) error
}

type ZoneRepository interface {
	Create(ctx context.Context, z *domain.Zone) error
	GetByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.Zone, error)
	ListByWarehouse(ctx context.Context, tenantID, warehouseID uuid.UUID) ([]domain.Zone, error)
}

type BinRepository interface {
	Create(ctx context.Context, b *domain.Bin) error
	Update(ctx context.Context, b *domain.Bin) error
	GetByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.Bin, error)
	GetByCode(ctx context.Context, tenantID, warehouseID uuid.UUID, code string) (*domain.Bin, error)
	List(ctx context.Context, filter domain.BinFilter) ([]domain.Bin, int64, error)
}

type StockRepository interface {
	Create(ctx context.Context, s *domain.StockLevel) error
	GetByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.StockLevel, error)
	GetForUpdate(ctx context.Context, tenantID, id uuid.UUID) (*domain.StockLevel, error) // FOR UPDATE lock
	GetByLocationAndLot(ctx context.Context, tenantID, productID, binID uuid.UUID, lot string) (*domain.StockLevel, error)
	Upsert(ctx context.Context, s *domain.StockLevel) error
	UpdateQuantities(ctx context.Context, id uuid.UUID, qty, reserved, quarantine, damaged float64) error
	List(ctx context.Context, filter domain.StockFilter) ([]domain.StockLevel, int64, error)
	GetExpiringLots(ctx context.Context, tenantID uuid.UUID, days int) ([]domain.StockLevel, error)
	GetStockLayersFIFO(ctx context.Context, tenantID, warehouseID, productID uuid.UUID) ([]domain.StockLevel, error)
	GetByLocationAndLotForUpdate(ctx context.Context, tenantID, productID, binID uuid.UUID, lot string) (*domain.StockLevel, error)
}

type LedgerRepository interface {
	CreateEntry(ctx context.Context, entry *domain.InventoryLedger) error
	ListByProduct(ctx context.Context, tenantID, productID uuid.UUID, page, pageSize int) ([]domain.InventoryLedger, int64, error)
	GetKardexBalanceAt(ctx context.Context, tenantID, productID, warehouseID uuid.UUID, atTime string) (float64, float64, error)
}

type StockAdjustmentRepository interface {
	Create(ctx context.Context, adj *domain.StockAdjustment) error
	GetByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.StockAdjustment, error)
	ListByStockID(ctx context.Context, tenantID, stockID uuid.UUID) ([]domain.StockAdjustment, error)
}

type TransferRepository interface {
	Create(ctx context.Context, t *domain.TransferLog) error
	GetByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.TransferLog, error)
	GetForUpdate(ctx context.Context, tenantID, id uuid.UUID) (*domain.TransferLog, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status domain.TransferStatus, confirmedBy *uuid.UUID, metadata map[string]any) error
	List(ctx context.Context, filter domain.TransferFilter) ([]*domain.TransferLog, int64, error)
}
