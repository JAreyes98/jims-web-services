package repository

import (
	"context"
	"errors"
	"purchase-service/internal/domain"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type pgRepository struct {
	db *gorm.DB
}

func NewPgRepository(db *gorm.DB) domain.Repository {
	return &pgRepository{db: db}
}

func (r *pgRepository) ExecTx(ctx context.Context, fn func(repos *domain.Repositories) error) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repos := &domain.Repositories{
			Supplier:      &pgSupplierRepo{db: tx},
			PurchaseOrder: &pgPORepo{db: tx},
			GoodsReceipt:  &pgReceiptRepo{db: tx},
		}
		return fn(repos)
	})
}

func (r *pgRepository) Suppliers() domain.SupplierRepository {
	return &pgSupplierRepo{db: r.db}
}

func (r *pgRepository) PurchaseOrders() domain.PurchaseOrderRepository {
	return &pgPORepo{db: r.db}
}

func (r *pgRepository) GoodsReceipts() domain.GoodsReceiptRepository {
	return &pgReceiptRepo{db: r.db}
}

// Supplier GORM Repo
type pgSupplierRepo struct{ db *gorm.DB }

func (r *pgSupplierRepo) Create(ctx context.Context, s *domain.Supplier) error {
	return r.db.WithContext(ctx).Create(s).Error
}

func (r *pgSupplierRepo) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.Supplier, error) {
	var s domain.Supplier
	err := r.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).First(&s).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &s, nil
}

func (r *pgSupplierRepo) GetByCode(ctx context.Context, tenantID uuid.UUID, code string) (*domain.Supplier, error) {
	var s domain.Supplier
	err := r.db.WithContext(ctx).Where("tenant_id = ? AND code = ?", tenantID, code).First(&s).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &s, nil
}

func (r *pgSupplierRepo) Update(ctx context.Context, s *domain.Supplier) error {
	return r.db.WithContext(ctx).Save(s).Error
}

func (r *pgSupplierRepo) Delete(ctx context.Context, tenantID, id uuid.UUID) error {
	return r.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).Delete(&domain.Supplier{}).Error
}

func (r *pgSupplierRepo) List(ctx context.Context, tenantID uuid.UUID) ([]domain.Supplier, error) {
	var list []domain.Supplier
	err := r.db.WithContext(ctx).Where("tenant_id = ?", tenantID).Find(&list).Error
	return list, err
}

// PurchaseOrder GORM Repo
type pgPORepo struct{ db *gorm.DB }

func (r *pgPORepo) Create(ctx context.Context, po *domain.PurchaseOrder) error {
	return r.db.WithContext(ctx).Create(po).Error
}

func (r *pgPORepo) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.PurchaseOrder, error) {
	var po domain.PurchaseOrder
	err := r.db.WithContext(ctx).Preload("Items").Preload("Supplier").
		Where("tenant_id = ? AND id = ?", tenantID, id).First(&po).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &po, nil
}

func (r *pgPORepo) GetByNumber(ctx context.Context, tenantID uuid.UUID, number string) (*domain.PurchaseOrder, error) {
	var po domain.PurchaseOrder
	err := r.db.WithContext(ctx).Where("tenant_id = ? AND order_number = ?", tenantID, number).First(&po).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &po, nil
}

func (r *pgPORepo) Update(ctx context.Context, po *domain.PurchaseOrder) error {
	return r.db.WithContext(ctx).Session(&gorm.Session{FullSaveAssociations: true}).Save(po).Error
}

func (r *pgPORepo) Delete(ctx context.Context, tenantID, id uuid.UUID) error {
	return r.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).Delete(&domain.PurchaseOrder{}).Error
}

func (r *pgPORepo) List(ctx context.Context, tenantID uuid.UUID, status string) ([]domain.PurchaseOrder, error) {
	var list []domain.PurchaseOrder
	q := r.db.WithContext(ctx).Preload("Items").Preload("Supplier").Where("tenant_id = ?", tenantID)
	if status != "" {
		q = q.Where("status = ?", status)
	}
	err := q.Find(&list).Error
	return list, err
}

// GoodsReceipt GORM Repo
type pgReceiptRepo struct{ db *gorm.DB }

func (r *pgReceiptRepo) Create(ctx context.Context, receipt *domain.GoodsReceipt) error {
	return r.db.WithContext(ctx).Create(receipt).Error
}

func (r *pgReceiptRepo) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.GoodsReceipt, error) {
	var gr domain.GoodsReceipt
	err := r.db.WithContext(ctx).Preload("Items").
		Where("tenant_id = ? AND id = ?", tenantID, id).First(&gr).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &gr, nil
}

func (r *pgReceiptRepo) GetByNumber(ctx context.Context, tenantID uuid.UUID, number string) (*domain.GoodsReceipt, error) {
	var gr domain.GoodsReceipt
	err := r.db.WithContext(ctx).Where("tenant_id = ? AND receipt_number = ?", tenantID, number).First(&gr).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &gr, nil
}

func (r *pgReceiptRepo) Update(ctx context.Context, receipt *domain.GoodsReceipt) error {
	return r.db.WithContext(ctx).Session(&gorm.Session{FullSaveAssociations: true}).Save(receipt).Error
}

func (r *pgReceiptRepo) List(ctx context.Context, tenantID uuid.UUID, poID *uuid.UUID) ([]domain.GoodsReceipt, error) {
	var list []domain.GoodsReceipt
	q := r.db.WithContext(ctx).Preload("Items").Where("tenant_id = ?", tenantID)
	if poID != nil && *poID != uuid.Nil {
		q = q.Where("purchase_order_id = ?", *poID)
	}
	err := q.Find(&list).Error
	return list, err
}
