package repository

import (
	"context"
	"errors"

	"warehouse-service/internal/domain"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type PgRepository struct {
	db *gorm.DB
}

func NewPgRepository(db *gorm.DB) *PgRepository {
	return &PgRepository{db: db}
}

func (r *PgRepository) ExecTx(ctx context.Context, fn func(repos *Repositories) error) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repos := &Repositories{
			Warehouse:  &pgWarehouseRepo{db: tx},
			Zone:       &pgZoneRepo{db: tx},
			Bin:        &pgBinRepo{db: tx},
			Stock:      &pgStockRepo{db: tx},
			Ledger:     &pgLedgerRepo{db: tx},
			Adjustment: &pgAdjustmentRepo{db: tx},
			Transfer:   &pgTransferRepo{db: tx},
		}
		return fn(repos)
	})
}

// --- Implementation: StockRepository ---

type pgStockRepo struct {
	db *gorm.DB
}

func (r *pgStockRepo) Create(ctx context.Context, s *domain.StockLevel) error {
	return r.db.WithContext(ctx).Create(s).Error
}

func (r *pgStockRepo) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.StockLevel, error) {
	var s domain.StockLevel
	err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, id).
		First(&s).Error
	if err != nil {
		return nil, err
	}
	s.ComputeAvailable()
	return &s, nil
}

func (r *pgStockRepo) GetForUpdate(ctx context.Context, tenantID, id uuid.UUID) (*domain.StockLevel, error) {
	var s domain.StockLevel
	err := r.db.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("tenant_id = ? AND id = ?", tenantID, id).
		First(&s).Error
	if err != nil {
		return nil, err
	}
	s.ComputeAvailable()
	return &s, nil
}

func (r *pgStockRepo) GetByLocationAndLot(ctx context.Context, tenantID, productID, binID uuid.UUID, lot string) (*domain.StockLevel, error) {
	var s domain.StockLevel
	err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND product_id = ? AND bin_id = ? AND COALESCE(lot_number, '') = ?", tenantID, productID, binID, lot).
		First(&s).Error
	if err != nil {
		return nil, err
	}
	s.ComputeAvailable()
	return &s, nil
}

func (r *pgStockRepo) GetByLocationAndLotForUpdate(ctx context.Context, tenantID, productID, binID uuid.UUID, lot string) (*domain.StockLevel, error) {
	var s domain.StockLevel
	err := r.db.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("tenant_id = ? AND product_id = ? AND bin_id = ? AND COALESCE(lot_number, '') = ?", tenantID, productID, binID, lot).
		First(&s).Error

	if err != nil {
		return nil, err
	}
	s.ComputeAvailable()
	return &s, nil
}

func (r *pgStockRepo) Upsert(ctx context.Context, s *domain.StockLevel) error {
	return r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{
				{Name: "tenant_id"},
				{Name: "product_id"},
				{Name: "bin_id"},
				{Name: "lot_number"},
			},
			DoUpdates: clause.Assignments(map[string]interface{}{
				"quantity":   gorm.Expr("stock_levels.quantity + EXCLUDED.quantity"),
				"unit_cost":  gorm.Expr("EXCLUDED.unit_cost"),
				"updated_at": gorm.Expr("NOW()"),
			}),
		}).
		Create(s).Error
}

func (r *pgStockRepo) UpdateQuantities(ctx context.Context, id uuid.UUID, qty, reserved, quarantine, damaged float64) error {
	return r.db.WithContext(ctx).
		Model(&domain.StockLevel{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"quantity":   qty,
			"reserved":   reserved,
			"quarantine": quarantine,
			"damaged":    damaged,
			"updated_at": gorm.Expr("NOW()"),
		}).Error
}

func (r *pgStockRepo) List(ctx context.Context, filter domain.StockFilter) ([]domain.StockLevel, int64, error) {
	var stocks []domain.StockLevel
	var total int64

	query := r.db.WithContext(ctx).Model(&domain.StockLevel{}).Where("tenant_id = ?", filter.TenantID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := query.Order("updated_at DESC").
		Limit(filter.GetLimit()).
		Offset(filter.GetOffset()).
		Find(&stocks).Error
	if err != nil {
		return nil, 0, err
	}

	for i := range stocks {
		stocks[i].ComputeAvailable()
	}

	return stocks, total, nil
}

func (r *pgStockRepo) GetStockLayersFIFO(ctx context.Context, tenantID, warehouseID, productID uuid.UUID) ([]domain.StockLevel, error) {
	var stocks []domain.StockLevel
	err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ? AND product_id = ? AND (quantity - reserved - quarantine - damaged) > 0", tenantID, warehouseID, productID).
		Order("created_at ASC").
		Find(&stocks).Error
	return stocks, err
}

func (r *pgStockRepo) GetExpiringLots(ctx context.Context, tenantID uuid.UUID, days int) ([]domain.StockLevel, error) {
	var stocks []domain.StockLevel
	err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND expiry_date IS NOT NULL AND expiry_date <= NOW() + (? || ' days')::INTERVAL AND quantity > 0", tenantID, days).
		Order("expiry_date ASC").
		Find(&stocks).Error
	return stocks, err
}

// --- Implementation: LedgerRepository ---

type pgLedgerRepo struct {
	db *gorm.DB
}

func (r *pgLedgerRepo) CreateEntry(ctx context.Context, entry *domain.InventoryLedger) error {
	return r.db.WithContext(ctx).Create(entry).Error
}

func (r *pgLedgerRepo) ListByProduct(ctx context.Context, tenantID, productID uuid.UUID, page, pageSize int) ([]domain.InventoryLedger, int64, error) {
	var entries []domain.InventoryLedger
	var total int64

	p := domain.Pagination{Page: page, PageSize: pageSize}
	query := r.db.WithContext(ctx).Model(&domain.InventoryLedger{}).
		Where("tenant_id = ? AND product_id = ?", tenantID, productID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := query.Order("created_at DESC").
		Limit(p.GetLimit()).
		Offset(p.GetOffset()).
		Find(&entries).Error

	return entries, total, err
}

func (r *pgLedgerRepo) GetKardexBalanceAt(ctx context.Context, tenantID, productID, warehouseID uuid.UUID, atTime string) (float64, float64, error) {
	var result struct {
		TotalQty  float64 `gorm:"column:total_qty"`
		TotalCost float64 `gorm:"column:total_cost"`
	}

	err := r.db.WithContext(ctx).
		Model(&domain.InventoryLedger{}).
		Select("COALESCE(SUM(qty_change), 0) AS total_qty, COALESCE(SUM(total_cost), 0) AS total_cost").
		Where("tenant_id = ? AND product_id = ? AND warehouse_id = ? AND created_at <= ?", tenantID, productID, warehouseID, atTime).
		Scan(&result).Error

	return result.TotalQty, result.TotalCost, err
}

// --- Implementation: StockAdjustmentRepository ---

type pgAdjustmentRepo struct {
	db *gorm.DB
}

func (r *pgAdjustmentRepo) Create(ctx context.Context, adj *domain.StockAdjustment) error {
	return r.db.WithContext(ctx).Create(adj).Error
}

func (r *pgAdjustmentRepo) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.StockAdjustment, error) {
	var adj domain.StockAdjustment
	err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, id).
		First(&adj).Error
	return &adj, err
}

func (r *pgAdjustmentRepo) ListByStockID(ctx context.Context, tenantID, stockID uuid.UUID) ([]domain.StockAdjustment, error) {
	var adjustments []domain.StockAdjustment
	err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND stock_id = ?", tenantID, stockID).
		Order("created_at DESC").
		Find(&adjustments).Error
	return adjustments, err
}

// Sub-repositorios

type pgWarehouseRepo struct{ db *gorm.DB }

func (r *pgWarehouseRepo) Create(ctx context.Context, w *domain.Warehouse) error {
	return r.db.WithContext(ctx).Create(w).Error
}

func (r *pgWarehouseRepo) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.Warehouse, error) {
	var w domain.Warehouse
	err := r.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).First(&w).Error
	return &w, err
}

func (r *pgWarehouseRepo) GetByCode(ctx context.Context, tenantID uuid.UUID, code string) (*domain.Warehouse, error) {
	var w domain.Warehouse
	err := r.db.WithContext(ctx).Where("tenant_id = ? AND code = ?", tenantID, code).First(&w).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &w, nil
}

func (r *pgWarehouseRepo) List(ctx context.Context, filter domain.WarehouseFilter) ([]domain.Warehouse, int64, error) {
	var list []domain.Warehouse
	var total int64
	query := r.db.WithContext(ctx).Model(&domain.Warehouse{}).Where("tenant_id = ?", filter.TenantID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := query.Limit(filter.GetLimit()).Offset(filter.GetOffset()).Find(&list).Error
	return list, total, err
}

func (r *pgWarehouseRepo) Update(ctx context.Context, w *domain.Warehouse) error {
	return r.db.WithContext(ctx).Save(w).Error
}

type pgZoneRepo struct{ db *gorm.DB }

func (r *pgZoneRepo) Create(ctx context.Context, z *domain.Zone) error {
	return r.db.WithContext(ctx).Create(z).Error
}

func (r *pgZoneRepo) Update(ctx context.Context, z *domain.Zone) error {
	return r.db.WithContext(ctx).Save(z).Error
}

func (r *pgZoneRepo) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.Zone, error) {
	var z domain.Zone
	err := r.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).First(&z).Error
	return &z, err
}

func (r *pgZoneRepo) ListByWarehouse(ctx context.Context, tenantID, warehouseID uuid.UUID) ([]domain.Zone, error) {
	var zones []domain.Zone
	err := r.db.WithContext(ctx).Where("tenant_id = ? AND warehouse_id = ?", tenantID, warehouseID).Find(&zones).Error
	return zones, err
}

type pgBinRepo struct{ db *gorm.DB }

func (r *pgBinRepo) Create(ctx context.Context, b *domain.Bin) error {
	return r.db.WithContext(ctx).Create(b).Error
}

func (r *pgBinRepo) Update(ctx context.Context, b *domain.Bin) error {
	return r.db.WithContext(ctx).Save(b).Error
}

func (r *pgBinRepo) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.Bin, error) {
	var b domain.Bin
	err := r.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).First(&b).Error
	return &b, err
}

func (r *pgBinRepo) GetByCode(ctx context.Context, tenantID, warehouseID uuid.UUID, code string) (*domain.Bin, error) {
	var b domain.Bin
	err := r.db.WithContext(ctx).Where("tenant_id = ? AND warehouse_id = ? AND code = ?", tenantID, warehouseID, code).First(&b).Error
	return &b, err
}

func (r *pgBinRepo) List(ctx context.Context, filter domain.BinFilter) ([]domain.Bin, int64, error) {
	var bins []domain.Bin
	var total int64
	query := r.db.WithContext(ctx).Model(&domain.Bin{}).Preload("Warehouse").Where("tenant_id = ?", filter.TenantID)

	if filter.WarehouseID != nil {
		query = query.Where("warehouse_id = ?", *filter.WarehouseID)
	}
	if filter.ZoneID != nil {
		query = query.Where("zone_id = ?", *filter.ZoneID)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := query.Limit(filter.GetLimit()).Offset(filter.GetOffset()).Find(&bins).Error
	return bins, total, err
}

type pgTransferRepo struct{ db *gorm.DB }

func (r *pgTransferRepo) Create(ctx context.Context, t *domain.TransferLog) error {
	return r.db.WithContext(ctx).Create(t).Error
}

func (r *pgTransferRepo) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.TransferLog, error) {
	var t domain.TransferLog
	err := r.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).First(&t).Error
	return &t, err
}

func (r *pgTransferRepo) GetForUpdate(ctx context.Context, tenantID, id uuid.UUID) (*domain.TransferLog, error) {
	var t domain.TransferLog
	err := r.db.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("tenant_id = ? AND id = ?", tenantID, id).
		First(&t).Error
	return &t, err
}

func (r *pgTransferRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.TransferStatus, confirmedBy *uuid.UUID, metadata map[string]any) error {
	updates := map[string]interface{}{
		"status":     status,
		"updated_at": gorm.Expr("NOW()"),
	}
	if confirmedBy != nil {
		updates["confirmed_by"] = *confirmedBy
	}
	if metadata != nil {
		updates["metadata"] = metadata
	}

	return r.db.WithContext(ctx).Model(&domain.TransferLog{}).Where("id = ?", id).Updates(updates).Error
}

func (r *pgTransferRepo) List(ctx context.Context, filter domain.TransferFilter) ([]*domain.TransferLog, int64, error) {
	var transfers []*domain.TransferLog
	var total int64

	query := r.db.WithContext(ctx).Model(&domain.TransferLog{}).Where("tenant_id = ?", filter.TenantID)

	if filter.ProductID != nil {
		query = query.Where("product_id = ?", *filter.ProductID)
	}
	if filter.SourceBinID != nil {
		query = query.Where("source_bin_id = ?", *filter.SourceBinID)
	}
	if filter.DestBinID != nil {
		query = query.Where("dest_bin_id = ?", *filter.DestBinID)
	}
	if filter.Status != nil {
		query = query.Where("status = ?", *filter.Status)
	}
	if filter.StartDate != nil {
		query = query.Where("created_at >= ?", *filter.StartDate)
	}
	if filter.EndDate != nil {
		query = query.Where("created_at <= ?", *filter.EndDate)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := query.Order("created_at DESC").
		Limit(filter.GetLimit()).
		Offset(filter.GetOffset()).
		Find(&transfers).Error

	return transfers, total, err
}
