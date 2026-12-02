package service

import (
	"context"
	"fmt"
	"purchase-service/internal/domain"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type JWTClaims struct {
	UserID      uuid.UUID `json:"user_id"`
	TenantID    uuid.UUID `json:"tenant_id"`
	Role        string    `json:"role"`
	AllowedApps []string  `json:"allowed_apps"`
	Permissions []string  `json:"permissions"`
	jwt.RegisteredClaims
}

type WarehouseReceiptPayload struct {
	TenantID        uuid.UUID
	WarehouseID     uuid.UUID
	GoodsReceiptID  uuid.UUID
	ReceiptNumber   string
	PurchaseOrderID uuid.UUID
	ReceivedBy      uuid.UUID
	Items           []WarehouseReceiptItem
}

type WarehouseReceiptItem struct {
	ProductID      uuid.UUID
	BinID          uuid.UUID
	QtyReceived    float64
	UnitCost       float64
	BatchNumber    string
	ExpirationDate *time.Time
}

type WarehouseReceiver interface {
	RecordGoodsReceipt(ctx context.Context, payload WarehouseReceiptPayload) error
}

type PurchaseService interface {
	CreateSupplier(ctx context.Context, s *domain.Supplier) (*domain.Supplier, error)
	GetSupplierByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.Supplier, error)
	ListSuppliers(ctx context.Context, tenantID uuid.UUID) ([]domain.Supplier, error)
	UpdateSupplier(ctx context.Context, s *domain.Supplier) (*domain.Supplier, error)
	DeleteSupplier(ctx context.Context, tenantID, id uuid.UUID) error

	CreatePO(ctx context.Context, po *domain.PurchaseOrder) (*domain.PurchaseOrder, error)
	GetPOByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.PurchaseOrder, error)
	ListPOs(ctx context.Context, tenantID uuid.UUID, status string) ([]domain.PurchaseOrder, error)
	UpdatePO(ctx context.Context, po *domain.PurchaseOrder) (*domain.PurchaseOrder, error)
	ApprovePO(ctx context.Context, tenantID, poID uuid.UUID) error
	CancelPO(ctx context.Context, tenantID, poID uuid.UUID) error
	DeletePO(ctx context.Context, tenantID, poID uuid.UUID) error

	CreateGoodsReceipt(ctx context.Context, receipt *domain.GoodsReceipt) (*domain.GoodsReceipt, error)
	GetGoodsReceiptByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.GoodsReceipt, error)
	ListGoodsReceipts(ctx context.Context, tenantID uuid.UUID, poID *uuid.UUID) ([]domain.GoodsReceipt, error)
}

type purchaseService struct {
	repo      domain.Repository
	warehouse WarehouseReceiver
}

func NewPurchaseService(repo domain.Repository, warehouse ...WarehouseReceiver) PurchaseService {
	var wh WarehouseReceiver
	if len(warehouse) > 0 {
		wh = warehouse[0]
	}
	return &purchaseService{
		repo:      repo,
		warehouse: wh,
	}
}

func (s *purchaseService) CreateSupplier(ctx context.Context, sup *domain.Supplier) (*domain.Supplier, error) {
	if sup == nil || sup.TenantID == uuid.Nil {
		return nil, fmt.Errorf("%w: tenant_id is required", domain.ErrValidation)
	}
	sup.Code = strings.TrimSpace(strings.ToUpper(sup.Code))
	sup.Name = strings.TrimSpace(sup.Name)
	sup.Email = strings.TrimSpace(sup.Email)
	sup.Phone = strings.TrimSpace(sup.Phone)
	sup.TaxID = strings.TrimSpace(sup.TaxID)

	if sup.Code == "" || sup.Name == "" {
		return nil, fmt.Errorf("%w: supplier code and name are required", domain.ErrValidation)
	}

	existing, err := s.repo.Suppliers().GetByCode(ctx, sup.TenantID, sup.Code)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, fmt.Errorf("%w: supplier code %s already exists", domain.ErrConflict, sup.Code)
	}

	if err := s.repo.Suppliers().Create(ctx, sup); err != nil {
		return nil, err
	}
	return sup, nil
}

func (s *purchaseService) GetSupplierByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.Supplier, error) {
	sup, err := s.repo.Suppliers().GetByID(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	if sup == nil {
		return nil, domain.ErrNotFound
	}
	return sup, nil
}

func (s *purchaseService) ListSuppliers(ctx context.Context, tenantID uuid.UUID) ([]domain.Supplier, error) {
	return s.repo.Suppliers().List(ctx, tenantID)
}

func (s *purchaseService) UpdateSupplier(ctx context.Context, sup *domain.Supplier) (*domain.Supplier, error) {
	if sup == nil || sup.TenantID == uuid.Nil || sup.ID == uuid.Nil {
		return nil, fmt.Errorf("%w: invalid supplier payload", domain.ErrValidation)
	}

	existing, err := s.repo.Suppliers().GetByID(ctx, sup.TenantID, sup.ID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, domain.ErrNotFound
	}

	sup.Code = strings.TrimSpace(strings.ToUpper(sup.Code))
	sup.Name = strings.TrimSpace(sup.Name)
	sup.Email = strings.TrimSpace(sup.Email)
	sup.Phone = strings.TrimSpace(sup.Phone)
	sup.TaxID = strings.TrimSpace(sup.TaxID)

	if sup.Code == "" || sup.Name == "" {
		return nil, fmt.Errorf("%w: supplier code and name are required", domain.ErrValidation)
	}

	if sup.Code != existing.Code {
		byCode, err := s.repo.Suppliers().GetByCode(ctx, sup.TenantID, sup.Code)
		if err != nil {
			return nil, err
		}
		if byCode != nil && byCode.ID != sup.ID {
			return nil, fmt.Errorf("%w: supplier code %s already exists", domain.ErrConflict, sup.Code)
		}
	}

	sup.CreatedAt = existing.CreatedAt
	if err := s.repo.Suppliers().Update(ctx, sup); err != nil {
		return nil, err
	}
	return sup, nil
}

func (s *purchaseService) DeleteSupplier(ctx context.Context, tenantID, id uuid.UUID) error {
	existing, err := s.repo.Suppliers().GetByID(ctx, tenantID, id)
	if err != nil {
		return err
	}
	if existing == nil {
		return domain.ErrNotFound
	}
	return s.repo.Suppliers().Delete(ctx, tenantID, id)
}

func calculatePOItems(items []domain.PurchaseOrderItem) (float64, error) {
	if len(items) == 0 {
		return 0, fmt.Errorf("%w: purchase order must have at least one item", domain.ErrValidation)
	}
	var total float64
	for i := range items {
		if items[i].ProductID == uuid.Nil {
			return 0, fmt.Errorf("%w: item[%d] product_id is required", domain.ErrValidation, i)
		}
		if items[i].QtyOrdered <= 0 {
			return 0, fmt.Errorf("%w: item[%d] qty_ordered must be greater than zero", domain.ErrValidation, i)
		}
		if items[i].UnitPrice < 0 {
			return 0, fmt.Errorf("%w: item[%d] unit_price cannot be negative", domain.ErrValidation, i)
		}
		items[i].TotalPrice = items[i].QtyOrdered * items[i].UnitPrice
		total += items[i].TotalPrice
	}
	return total, nil
}

func (s *purchaseService) CreatePO(ctx context.Context, po *domain.PurchaseOrder) (*domain.PurchaseOrder, error) {
	if po == nil || po.TenantID == uuid.Nil {
		return nil, fmt.Errorf("%w: tenant_id is required", domain.ErrValidation)
	}
	if po.SupplierID == uuid.Nil || po.WarehouseID == uuid.Nil {
		return nil, fmt.Errorf("%w: supplier_id and warehouse_id are required", domain.ErrValidation)
	}

	po.OrderNumber = strings.TrimSpace(po.OrderNumber)
	if po.OrderNumber == "" {
		po.OrderNumber = fmt.Sprintf("PO-%s-%s", time.Now().UTC().Format("20060102"), uuid.New().String()[:8])
	}

	supplier, err := s.repo.Suppliers().GetByID(ctx, po.TenantID, po.SupplierID)
	if err != nil {
		return nil, err
	}
	if supplier == nil {
		return nil, fmt.Errorf("%w: supplier not found", domain.ErrNotFound)
	}
	if !supplier.IsActive {
		return nil, fmt.Errorf("%w: supplier is inactive", domain.ErrValidation)
	}

	total, err := calculatePOItems(po.Items)
	if err != nil {
		return nil, err
	}
	for i := range po.Items {
		po.Items[i].QtyReceived = 0
	}

	po.TotalAmount = total
	po.Status = domain.POStatusDraft
	if po.OrderDate.IsZero() {
		po.OrderDate = time.Now().UTC()
	}

	existing, err := s.repo.PurchaseOrders().GetByNumber(ctx, po.TenantID, po.OrderNumber)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, fmt.Errorf("%w: order number %s already exists", domain.ErrConflict, po.OrderNumber)
	}

	if err := s.repo.PurchaseOrders().Create(ctx, po); err != nil {
		return nil, err
	}
	return po, nil
}

func (s *purchaseService) GetPOByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.PurchaseOrder, error) {
	po, err := s.repo.PurchaseOrders().GetByID(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	if po == nil {
		return nil, domain.ErrNotFound
	}
	return po, nil
}

func (s *purchaseService) ListPOs(ctx context.Context, tenantID uuid.UUID, status string) ([]domain.PurchaseOrder, error) {
	normalized := strings.TrimSpace(strings.ToUpper(status))
	return s.repo.PurchaseOrders().List(ctx, tenantID, normalized)
}

func (s *purchaseService) UpdatePO(ctx context.Context, po *domain.PurchaseOrder) (*domain.PurchaseOrder, error) {
	if po == nil || po.TenantID == uuid.Nil || po.ID == uuid.Nil {
		return nil, fmt.Errorf("%w: invalid purchase order payload", domain.ErrValidation)
	}

	existing, err := s.repo.PurchaseOrders().GetByID(ctx, po.TenantID, po.ID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, domain.ErrNotFound
	}
	if existing.Status != domain.POStatusDraft {
		return nil, fmt.Errorf("%w: cannot update purchase order in %s status", domain.ErrInvalidState, existing.Status)
	}

	if po.SupplierID == uuid.Nil || po.WarehouseID == uuid.Nil {
		return nil, fmt.Errorf("%w: supplier_id and warehouse_id are required", domain.ErrValidation)
	}

	supplier, err := s.repo.Suppliers().GetByID(ctx, po.TenantID, po.SupplierID)
	if err != nil {
		return nil, err
	}
	if supplier == nil {
		return nil, fmt.Errorf("%w: supplier not found", domain.ErrNotFound)
	}
	if !supplier.IsActive {
		return nil, fmt.Errorf("%w: supplier is inactive", domain.ErrValidation)
	}

	total, err := calculatePOItems(po.Items)
	if err != nil {
		return nil, err
	}

	po.OrderNumber = strings.TrimSpace(po.OrderNumber)
	if po.OrderNumber == "" {
		po.OrderNumber = existing.OrderNumber
	} else if po.OrderNumber != existing.OrderNumber {
		byNum, err := s.repo.PurchaseOrders().GetByNumber(ctx, po.TenantID, po.OrderNumber)
		if err != nil {
			return nil, err
		}
		if byNum != nil && byNum.ID != po.ID {
			return nil, fmt.Errorf("%w: order number %s already exists", domain.ErrConflict, po.OrderNumber)
		}
	}

	if po.OrderDate.IsZero() {
		po.OrderDate = existing.OrderDate
	}
	for i := range po.Items {
		po.Items[i].PurchaseOrderID = po.ID
		po.Items[i].QtyReceived = 0
	}
	po.TotalAmount = total
	po.Status = domain.POStatusDraft
	po.CreatedAt = existing.CreatedAt

	if err := s.repo.PurchaseOrders().Update(ctx, po); err != nil {
		return nil, err
	}
	return po, nil
}

func (s *purchaseService) ApprovePO(ctx context.Context, tenantID, poID uuid.UUID) error {
	po, err := s.repo.PurchaseOrders().GetByID(ctx, tenantID, poID)
	if err != nil {
		return err
	}
	if po == nil {
		return domain.ErrNotFound
	}
	if po.Status != domain.POStatusDraft {
		return fmt.Errorf("%w: only DRAFT orders can be approved, current: %s", domain.ErrInvalidState, po.Status)
	}
	if len(po.Items) == 0 {
		return fmt.Errorf("%w: cannot approve purchase order without items", domain.ErrValidation)
	}

	po.Status = domain.POStatusApproved
	return s.repo.PurchaseOrders().Update(ctx, po)
}

func (s *purchaseService) CancelPO(ctx context.Context, tenantID, poID uuid.UUID) error {
	po, err := s.repo.PurchaseOrders().GetByID(ctx, tenantID, poID)
	if err != nil {
		return err
	}
	if po == nil {
		return domain.ErrNotFound
	}
	if po.Status == domain.POStatusCompleted || po.Status == domain.POStatusPartial {
		return fmt.Errorf("%w: cannot cancel order with received stock, status: %s", domain.ErrInvalidState, po.Status)
	}
	if po.Status == domain.POStatusCancelled {
		return nil
	}

	po.Status = domain.POStatusCancelled
	return s.repo.PurchaseOrders().Update(ctx, po)
}

func (s *purchaseService) DeletePO(ctx context.Context, tenantID, poID uuid.UUID) error {
	po, err := s.repo.PurchaseOrders().GetByID(ctx, tenantID, poID)
	if err != nil {
		return err
	}
	if po == nil {
		return domain.ErrNotFound
	}
	if po.Status != domain.POStatusDraft && po.Status != domain.POStatusCancelled {
		return fmt.Errorf("%w: only DRAFT or CANCELLED orders can be deleted", domain.ErrInvalidState)
	}

	return s.repo.PurchaseOrders().Delete(ctx, tenantID, poID)
}

func (s *purchaseService) CreateGoodsReceipt(ctx context.Context, receipt *domain.GoodsReceipt) (*domain.GoodsReceipt, error) {
	if receipt == nil || receipt.TenantID == uuid.Nil {
		return nil, fmt.Errorf("%w: tenant_id is required", domain.ErrValidation)
	}
	if receipt.PurchaseOrderID == uuid.Nil {
		return nil, fmt.Errorf("%w: purchase_order_id is required", domain.ErrValidation)
	}
	if receipt.ReceivedBy == uuid.Nil {
		return nil, fmt.Errorf("%w: received_by is required", domain.ErrValidation)
	}
	if len(receipt.Items) == 0 {
		return nil, fmt.Errorf("%w: goods receipt must contain at least one item", domain.ErrValidation)
	}

	receipt.ReceiptNumber = strings.TrimSpace(receipt.ReceiptNumber)
	if receipt.ReceiptNumber == "" {
		receipt.ReceiptNumber = fmt.Sprintf("GR-%s-%s", time.Now().UTC().Format("20060102"), uuid.New().String()[:8])
	}

	for i := range receipt.Items {
		if receipt.Items[i].ProductID == uuid.Nil || receipt.Items[i].BinID == uuid.Nil {
			return nil, fmt.Errorf("%w: item[%d] product_id and bin_id are required", domain.ErrValidation, i)
		}
		if receipt.Items[i].QtyReceived <= 0 {
			return nil, fmt.Errorf("%w: item[%d] qty_received must be greater than zero", domain.ErrValidation, i)
		}
		if receipt.Items[i].UnitCost < 0 {
			return nil, fmt.Errorf("%w: item[%d] unit_cost cannot be negative", domain.ErrValidation, i)
		}
	}

	existingNumber, err := s.repo.GoodsReceipts().GetByNumber(ctx, receipt.TenantID, receipt.ReceiptNumber)
	if err != nil {
		return nil, err
	}
	if existingNumber != nil {
		return nil, fmt.Errorf("%w: receipt number %s already exists", domain.ErrConflict, receipt.ReceiptNumber)
	}

	err = s.repo.ExecTx(ctx, func(repos *domain.Repositories) error {
		po, err := repos.PurchaseOrder.GetByID(ctx, receipt.TenantID, receipt.PurchaseOrderID)
		if err != nil {
			return err
		}
		if po == nil {
			return fmt.Errorf("%w: associated purchase order not found", domain.ErrNotFound)
		}
		if po.Status != domain.POStatusApproved && po.Status != domain.POStatusPartial {
			return fmt.Errorf("%w: cannot receive goods for order in status: %s", domain.ErrInvalidState, po.Status)
		}

		receipt.WarehouseID = po.WarehouseID
		receipt.Status = domain.ReceiptStatusCompleted

		itemMap := make(map[uuid.UUID]*domain.PurchaseOrderItem, len(po.Items))
		for i := range po.Items {
			itemMap[po.Items[i].ProductID] = &po.Items[i]
		}

		for i := range receipt.Items {
			rItem := &receipt.Items[i]
			poItem, exists := itemMap[rItem.ProductID]
			if !exists {
				return fmt.Errorf("%w: product %s is not part of purchase order", domain.ErrProductNotInOrder, rItem.ProductID)
			}
			if rItem.UnitCost == 0 {
				rItem.UnitCost = poItem.UnitPrice
			}
			remaining := poItem.QtyOrdered - poItem.QtyReceived
			if rItem.QtyReceived > remaining+1e-9 {
				return fmt.Errorf("%w: product %s max allowed is %.4f", domain.ErrOverReceipt, rItem.ProductID, remaining)
			}
			poItem.QtyReceived += rItem.QtyReceived
		}

		allCompleted := true
		anyReceived := false
		for _, item := range po.Items {
			if item.QtyReceived < item.QtyOrdered-1e-9 {
				allCompleted = false
			}
			if item.QtyReceived > 0 {
				anyReceived = true
			}
		}

		if allCompleted {
			po.Status = domain.POStatusCompleted
		} else if anyReceived {
			po.Status = domain.POStatusPartial
		}

		if err := repos.PurchaseOrder.Update(ctx, po); err != nil {
			return err
		}

		return repos.GoodsReceipt.Create(ctx, receipt)
	})
	if err != nil {
		return nil, err
	}

	if s.warehouse != nil {
		whItems := make([]WarehouseReceiptItem, len(receipt.Items))
		for i, item := range receipt.Items {
			whItems[i] = WarehouseReceiptItem{
				ProductID:      item.ProductID,
				BinID:          item.BinID,
				QtyReceived:    item.QtyReceived,
				UnitCost:       item.UnitCost,
				BatchNumber:    item.BatchNumber,
				ExpirationDate: item.ExpirationDate,
			}
		}

		payload := WarehouseReceiptPayload{
			TenantID:        receipt.TenantID,
			WarehouseID:     receipt.WarehouseID,
			GoodsReceiptID:  receipt.ID,
			ReceiptNumber:   receipt.ReceiptNumber,
			PurchaseOrderID: receipt.PurchaseOrderID,
			ReceivedBy:      receipt.ReceivedBy,
			Items:           whItems,
		}

		if err := s.warehouse.RecordGoodsReceipt(ctx, payload); err != nil {
			return nil, err
		}
	}

	return receipt, nil
}

func (s *purchaseService) GetGoodsReceiptByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.GoodsReceipt, error) {
	gr, err := s.repo.GoodsReceipts().GetByID(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	if gr == nil {
		return nil, domain.ErrNotFound
	}
	return gr, nil
}

func (s *purchaseService) ListGoodsReceipts(ctx context.Context, tenantID uuid.UUID, poID *uuid.UUID) ([]domain.GoodsReceipt, error) {
	return s.repo.GoodsReceipts().List(ctx, tenantID, poID)
}
