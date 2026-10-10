package service

import (
	"context"
	"errors"
	"fmt"
	"purchase-service/internal/domain"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type PurchaseService interface {
	// Proveedores
	CreateSupplier(ctx context.Context, s *domain.Supplier) error
	GetSupplierByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.Supplier, error)
	ListSuppliers(ctx context.Context, tenantID uuid.UUID) ([]domain.Supplier, error)
	UpdateSupplier(ctx context.Context, s *domain.Supplier) error
	DeleteSupplier(ctx context.Context, tenantID, id uuid.UUID) error

	// Ordenes de Compra
	CreatePO(ctx context.Context, po *domain.PurchaseOrder) error
	GetPOByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.PurchaseOrder, error)
	ListPOs(ctx context.Context, tenantID uuid.UUID, status string) ([]domain.PurchaseOrder, error)
	UpdatePO(ctx context.Context, po *domain.PurchaseOrder) error
	ApprovePO(ctx context.Context, tenantID, poID uuid.UUID) error
	CancelPO(ctx context.Context, tenantID, poID uuid.UUID) error
	DeletePO(ctx context.Context, tenantID, poID uuid.UUID) error

	// Recepciones de Mercadería
	CreateGoodsReceipt(ctx context.Context, receipt *domain.GoodsReceipt) error
	GetGoodsReceiptByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.GoodsReceipt, error)
	ListGoodsReceipts(ctx context.Context, tenantID uuid.UUID, poID *uuid.UUID) ([]domain.GoodsReceipt, error)
}

type purchaseService struct {
	repo domain.Repository
}

func NewPurchaseService(repo domain.Repository) PurchaseService {
	return &purchaseService{repo: repo}
}

// Supplier logic
func (s *purchaseService) CreateSupplier(ctx context.Context, sup *domain.Supplier) error {
	existing, err := s.repo.Suppliers().GetByCode(ctx, sup.TenantID, sup.Code)
	if err != nil {
		return err
	}
	if existing != nil {
		return errors.New("supplier code already exists")
	}
	return s.repo.Suppliers().Create(ctx, sup)
}

func (s *purchaseService) GetSupplierByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.Supplier, error) {
	return s.repo.Suppliers().GetByID(ctx, tenantID, id)
}

func (s *purchaseService) ListSuppliers(ctx context.Context, tenantID uuid.UUID) ([]domain.Supplier, error) {
	return s.repo.Suppliers().List(ctx, tenantID)
}

func (s *purchaseService) UpdateSupplier(ctx context.Context, sup *domain.Supplier) error {
	existing, err := s.repo.Suppliers().GetByID(ctx, sup.TenantID, sup.ID)
	if err != nil {
		return err
	}
	if existing == nil {
		return errors.New("supplier not found")
	}
	return s.repo.Suppliers().Update(ctx, sup)
}

func (s *purchaseService) DeleteSupplier(ctx context.Context, tenantID, id uuid.UUID) error {
	return s.repo.Suppliers().Delete(ctx, tenantID, id)
}

// Purchase Order logic
func (s *purchaseService) CreatePO(ctx context.Context, po *domain.PurchaseOrder) error {
	var total float64
	for i := range po.Items {
		po.Items[i].TotalPrice = po.Items[i].QtyOrdered * po.Items[i].UnitPrice
		total += po.Items[i].TotalPrice
	}
	po.TotalAmount = total
	po.Status = domain.POStatusDraft
	if po.OrderDate.IsZero() {
		po.OrderDate = time.Now()
	}

	existing, err := s.repo.PurchaseOrders().GetByNumber(ctx, po.TenantID, po.OrderNumber)
	if err != nil {
		return err
	}
	if existing != nil {
		return errors.New("order number already exists")
	}

	return s.repo.PurchaseOrders().Create(ctx, po)
}

func (s *purchaseService) GetPOByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.PurchaseOrder, error) {
	return s.repo.PurchaseOrders().GetByID(ctx, tenantID, id)
}

func (s *purchaseService) ListPOs(ctx context.Context, tenantID uuid.UUID, status string) ([]domain.PurchaseOrder, error) {
	return s.repo.PurchaseOrders().List(ctx, tenantID, status)
}

func (s *purchaseService) UpdatePO(ctx context.Context, po *domain.PurchaseOrder) error {
	existing, err := s.repo.PurchaseOrders().GetByID(ctx, po.TenantID, po.ID)
	if err != nil {
		return err
	}
	if existing == nil {
		return errors.New("purchase order not found")
	}

	// Solo se pueden modificar órdenes en borrador
	if existing.Status != domain.POStatusDraft {
		return fmt.Errorf("cannot update purchase order in %s status", existing.Status)
	}

	var total float64
	for i := range po.Items {
		po.Items[i].TotalPrice = po.Items[i].QtyOrdered * po.Items[i].UnitPrice
		total += po.Items[i].TotalPrice
	}
	po.TotalAmount = total
	po.Status = domain.POStatusDraft

	return s.repo.PurchaseOrders().Update(ctx, po)
}

func (s *purchaseService) ApprovePO(ctx context.Context, tenantID, poID uuid.UUID) error {
	po, err := s.repo.PurchaseOrders().GetByID(ctx, tenantID, poID)
	if err != nil {
		return err
	}
	if po == nil {
		return errors.New("purchase order not found")
	}
	if po.Status != domain.POStatusDraft {
		return fmt.Errorf("only DRAFT orders can be approved, current: %s", po.Status)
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
		return errors.New("purchase order not found")
	}
	if po.Status == domain.POStatusCompleted || po.Status == domain.POStatusPartial {
		return fmt.Errorf("cannot cancel order with received stock, status: %s", po.Status)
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
		return errors.New("purchase order not found")
	}
	if po.Status != domain.POStatusDraft && po.Status != domain.POStatusCancelled {
		return fmt.Errorf("only DRAFT or CANCELLED orders can be deleted")
	}

	return s.repo.PurchaseOrders().Delete(ctx, tenantID, poID)
}

// GoodsReceipt Logic
func (s *purchaseService) CreateGoodsReceipt(ctx context.Context, receipt *domain.GoodsReceipt) error {
	return s.repo.ExecTx(ctx, func(repos *domain.Repositories) error {
		po, err := repos.PurchaseOrder.GetByID(ctx, receipt.TenantID, receipt.PurchaseOrderID)
		if err != nil {
			return err
		}
		if po == nil {
			return errors.New("associated purchase order not found")
		}

		if po.Status != domain.POStatusApproved && po.Status != domain.POStatusPartial {
			return fmt.Errorf("cannot receive goods for order in status: %s", po.Status)
		}

		receipt.WarehouseID = po.WarehouseID
		receipt.Status = domain.ReceiptStatusCompleted

		// Validar y actualizar cantidades recibidas en los items de la PO
		itemMap := make(map[uuid.UUID]*domain.PurchaseOrderItem)
		for i := range po.Items {
			itemMap[po.Items[i].ProductID] = &po.Items[i]
		}

		for _, rItem := range receipt.Items {
			poItem, exists := itemMap[rItem.ProductID]
			if !exists {
				return fmt.Errorf("product %s is not part of purchase order", rItem.ProductID)
			}
			if poItem.QtyReceived+rItem.QtyReceived > poItem.QtyOrdered {
				return fmt.Errorf("over-receiving not allowed for product %s. Max allowed: %.2f",
					rItem.ProductID, poItem.QtyOrdered-poItem.QtyReceived)
			}
			poItem.QtyReceived += rItem.QtyReceived
		}

		// Determinar nuevo estatus de la PO
		allCompleted := true
		anyReceived := false
		for _, item := range po.Items {
			if item.QtyReceived < item.QtyOrdered {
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
}

func (s *purchaseService) GetGoodsReceiptByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.GoodsReceipt, error) {
	return s.repo.GoodsReceipts().GetByID(ctx, tenantID, id)
}

func (s *purchaseService) ListGoodsReceipts(ctx context.Context, tenantID uuid.UUID, poID *uuid.UUID) ([]domain.GoodsReceipt, error) {
	return s.repo.GoodsReceipts().List(ctx, tenantID, poID)
}

type JWTClaims struct {
	UserID      uuid.UUID `json:"user_id"`
	TenantID    uuid.UUID `json:"tenant_id"`
	Role        string    `json:"role"`
	AllowedApps []string  `json:"allowed_apps"` // ej: ["inventory", "billing"]
	Permissions []string  `json:"permissions"`  // ej: ["inventory:read", "billing:write"]
	jwt.RegisteredClaims
}
