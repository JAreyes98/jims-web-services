package domain

import (
	"context"

	"github.com/google/uuid"
)

type Repositories struct {
	Supplier      SupplierRepository
	PurchaseOrder PurchaseOrderRepository
	GoodsReceipt  GoodsReceiptRepository
}

type SupplierRepository interface {
	Create(ctx context.Context, supplier *Supplier) error
	GetByID(ctx context.Context, tenantID, id uuid.UUID) (*Supplier, error)
	GetByCode(ctx context.Context, tenantID uuid.UUID, code string) (*Supplier, error)
	Update(ctx context.Context, supplier *Supplier) error
	Delete(ctx context.Context, tenantID, id uuid.UUID) error
	List(ctx context.Context, tenantID uuid.UUID) ([]Supplier, error)
}

type PurchaseOrderRepository interface {
	Create(ctx context.Context, po *PurchaseOrder) error
	GetByID(ctx context.Context, tenantID, id uuid.UUID) (*PurchaseOrder, error)
	GetByNumber(ctx context.Context, tenantID uuid.UUID, number string) (*PurchaseOrder, error)
	Update(ctx context.Context, po *PurchaseOrder) error
	Delete(ctx context.Context, tenantID, id uuid.UUID) error
	List(ctx context.Context, tenantID uuid.UUID, status string) ([]PurchaseOrder, error)
}

type GoodsReceiptRepository interface {
	Create(ctx context.Context, receipt *GoodsReceipt) error
	GetByID(ctx context.Context, tenantID, id uuid.UUID) (*GoodsReceipt, error)
	GetByNumber(ctx context.Context, tenantID uuid.UUID, number string) (*GoodsReceipt, error)
	Update(ctx context.Context, receipt *GoodsReceipt) error
	List(ctx context.Context, tenantID uuid.UUID, poID *uuid.UUID) ([]GoodsReceipt, error)
}

type Repository interface {
	ExecTx(ctx context.Context, fn func(repos *Repositories) error) error
	Suppliers() SupplierRepository
	PurchaseOrders() PurchaseOrderRepository
	GoodsReceipts() GoodsReceiptRepository
}
