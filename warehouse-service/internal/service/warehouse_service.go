package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"warehouse-service/internal/domain"
	"warehouse-service/internal/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type warehouseService struct {
	repo repository.UnitOfWork
}

func NewWarehouseService(repo repository.UnitOfWork) domain.InventoryUseCase {
	return &warehouseService{repo: repo}
}

// --- Warehouse Management ---

func (s *warehouseService) CreateWarehouse(ctx context.Context, tenantID uuid.UUID, req domain.CreateWarehouseRequest) (*domain.Warehouse, error) {
	wh := &domain.Warehouse{
		ID:            uuid.New(),
		TenantID:      tenantID,
		Code:          req.Code,
		Name:          req.Name,
		Address:       req.Address,
		CostingMethod: req.CostingMethod,
		IsActive:      true,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	err := s.repo.ExecTx(ctx, func(repos *repository.Repositories) error {
		existing, _ := repos.Warehouse.GetByCode(ctx, tenantID, req.Code)
		if existing != nil {
			return errors.New("warehouse code already exists")
		}
		return repos.Warehouse.Create(ctx, wh)
	})

	if err != nil {
		return nil, err
	}
	return wh, nil
}

func (s *warehouseService) GetWarehouseByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.Warehouse, error) {
	var wh *domain.Warehouse
	err := s.repo.ExecTx(ctx, func(repos *repository.Repositories) error {
		var err error
		wh, err = repos.Warehouse.GetByID(ctx, tenantID, id)
		return err
	})
	return wh, err
}

func (s *warehouseService) ListWarehouses(ctx context.Context, tenantID uuid.UUID) ([]*domain.Warehouse, error) {
	filter := domain.WarehouseFilter{TenantID: tenantID}
	var list []domain.Warehouse
	err := s.repo.ExecTx(ctx, func(repos *repository.Repositories) error {
		var err error
		list, _, err = repos.Warehouse.List(ctx, filter)
		return err
	})
	if err != nil {
		return nil, err
	}

	result := make([]*domain.Warehouse, len(list))
	for i := range list {
		result[i] = &list[i]
	}
	return result, nil
}

// --- Zone & Bin Management ---

func (s *warehouseService) CreateZone(ctx context.Context, tenantID uuid.UUID, req domain.CreateZoneRequest) (*domain.Zone, error) {
	whID, err := uuid.Parse(req.WarehouseID)
	if err != nil {
		return nil, errors.New("invalid warehouse_id")
	}

	z := &domain.Zone{
		ID:          uuid.New(),
		WarehouseID: whID,
		TenantID:    tenantID,
		Code:        req.Code,
		Name:        req.Name,
		Description: req.Description,
		IsActive:    true,
		CreatedAt:   time.Now(),
	}

	err = s.repo.ExecTx(ctx, func(repos *repository.Repositories) error {
		return repos.Zone.Create(ctx, z)
	})

	return z, err
}

func (s *warehouseService) CreateBin(ctx context.Context, tenantID uuid.UUID, req domain.CreateBinRequest) (*domain.Bin, error) {
	whID, err := uuid.Parse(req.WarehouseID)
	if err != nil {
		return nil, errors.New("invalid warehouse_id")
	}

	b := &domain.Bin{
		ID:          uuid.New(),
		WarehouseID: whID,
		TenantID:    tenantID,
		Code:        req.Code,
		Aisle:       req.Aisle,
		Rack:        req.Rack,
		Level:       req.Level,
		IsPickable:  true,
		IsActive:    true,
		CreatedAt:   time.Now(),
	}

	err = s.repo.ExecTx(ctx, func(repos *repository.Repositories) error {
		return repos.Bin.Create(ctx, b)
	})

	return b, err
}

func (s *warehouseService) UpdateBin(ctx context.Context, tenantID uuid.UUID, binID uuid.UUID, req domain.CreateBinRequest) (*domain.Bin, error) {
	whID, err := uuid.Parse(req.WarehouseID)
	if err != nil {
		return nil, errors.New("invalid warehouse_id")
	}

	var updatedBin *domain.Bin

	err = s.repo.ExecTx(ctx, func(repos *repository.Repositories) error {
		// 1. Verificar que el bin exista y pertenezca al tenant
		existing, err := repos.Bin.GetByID(ctx, tenantID, binID)
		if err != nil {
			return errors.New("bin not found")
		}

		// 2. Actualizar los campos permitidos
		existing.WarehouseID = whID
		existing.Code = req.Code
		existing.Aisle = req.Aisle
		existing.Rack = req.Rack
		existing.Level = req.Level

		// 3. Guardar cambios en el repositorio
		if err := repos.Bin.Update(ctx, existing); err != nil {
			return err
		}

		updatedBin = existing
		return nil
	})

	return updatedBin, err
}

func (s *warehouseService) ListBins(ctx context.Context, tenantID, zoneID uuid.UUID) ([]*domain.Bin, error) {
	filter := domain.BinFilter{
		TenantID: tenantID,
		ZoneID:   &zoneID,
	}
	var list []domain.Bin
	err := s.repo.ExecTx(ctx, func(repos *repository.Repositories) error {
		var err error
		list, _, err = repos.Bin.List(ctx, filter)
		return err
	})
	if err != nil {
		return nil, err
	}

	result := make([]*domain.Bin, len(list))
	for i := range list {
		result[i] = &list[i]
	}
	return result, nil
}

func (s *warehouseService) GetZoneByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.Zone, error) {
	var zone *domain.Zone
	err := s.repo.ExecTx(ctx, func(repos *repository.Repositories) error {
		var err error
		zone, err = repos.Zone.GetByID(ctx, tenantID, id)
		return err
	})
	return zone, err
}

func (s *warehouseService) ListZones(ctx context.Context, tenantID, warehouseID uuid.UUID) ([]*domain.Zone, error) {
	var list []domain.Zone
	err := s.repo.ExecTx(ctx, func(repos *repository.Repositories) error {
		var err error
		list, err = repos.Zone.ListByWarehouse(ctx, tenantID, warehouseID)
		return err
	})
	if err != nil {
		return nil, err
	}

	result := make([]*domain.Zone, len(list))
	for i := range list {
		result[i] = &list[i]
	}
	return result, nil
}

func (s *warehouseService) GetBinByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.Bin, error) {
	var bin *domain.Bin
	err := s.repo.ExecTx(ctx, func(repos *repository.Repositories) error {
		var err error
		bin, err = repos.Bin.GetByID(ctx, tenantID, id)
		return err
	})
	return bin, err
}

// --- Inventory & Stock Operations ---

func (s *warehouseService) GetStock(ctx context.Context, tenantID, stockID uuid.UUID) (*domain.StockLevel, error) {
	var stock *domain.StockLevel
	err := s.repo.ExecTx(ctx, func(repos *repository.Repositories) error {
		var err error
		stock, err = repos.Stock.GetByID(ctx, tenantID, stockID)
		return err
	})
	return stock, err
}

func (s *warehouseService) ListStock(ctx context.Context, tenantID, warehouseID uuid.UUID) ([]*domain.StockLevel, error) {
	filter := domain.StockFilter{
		TenantID:    tenantID,
		WarehouseID: &warehouseID,
	}

	var list []domain.StockLevel
	err := s.repo.ExecTx(ctx, func(repos *repository.Repositories) error {
		var err error
		list, _, err = repos.Stock.List(ctx, filter)
		return err
	})
	if err != nil {
		return nil, err
	}

	result := make([]*domain.StockLevel, len(list))
	for i := range list {
		result[i] = &list[i]
	}
	return result, nil
}

func (s *warehouseService) CreateAdjustment(ctx context.Context, tenantID, userID uuid.UUID, req domain.CreateAdjustmentRequest) (*domain.StockAdjustment, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	var adj *domain.StockAdjustment

	err := s.repo.ExecTx(ctx, func(repos *repository.Repositories) error {
		var stock *domain.StockLevel

		if req.StockID != "" {
			stockID, err := uuid.Parse(req.StockID)
			if err != nil {
				return errors.New("invalid stock_id format")
			}
			stock, err = repos.Stock.GetForUpdate(ctx, tenantID, stockID)
			if err != nil {
				return err
			}
		} else {
			productID, err := uuid.Parse(req.ProductID)
			if err != nil {
				return errors.New("invalid product_id format")
			}
			binID, err := uuid.Parse(req.BinID)
			if err != nil {
				return errors.New("invalid bin_id format")
			}

			// Intentar buscar por ubicación
			stock, err = repos.Stock.GetByLocationAndLotForUpdate(ctx, tenantID, productID, binID, "")

			// Si no existe, crear la cabecera con cantidad 0
			if errors.Is(err, gorm.ErrRecordNotFound) || stock == nil {
				// Obtener el WarehouseID desde el Bin
				bin, errBin := repos.Bin.GetByID(ctx, tenantID, binID)
				if errBin != nil {
					return fmt.Errorf("bin not found: %w", errBin)
				}

				newStock := &domain.StockLevel{
					ID:          uuid.New(),
					TenantID:    tenantID,
					WarehouseID: bin.WarehouseID,
					ProductID:   productID,
					BinID:       binID,
					Quantity:    0,
					UnitCost:    req.UnitCost,
					UpdatedAt:   time.Now(),
				}

				if errCreate := repos.Stock.Create(ctx, newStock); errCreate != nil {
					return errCreate
				}

				// Recoger el registro recién creado con bloqueo
				stock, err = repos.Stock.GetByLocationAndLotForUpdate(ctx, tenantID, productID, binID, "")
				if err != nil {
					return err
				}
			} else if err != nil {
				return err
			}
		}

		qtyBefore := stock.Quantity
		qtyAfter := qtyBefore + req.QtyAdjusted

		if qtyAfter < 0 {
			return errors.New("adjustment results in negative stock quantity")
		}

		unitCost := stock.UnitCost
		if req.QtyAdjusted > 0 && req.UnitCost > 0 {
			totalValBefore := qtyBefore * stock.UnitCost
			totalValAdded := req.QtyAdjusted * req.UnitCost
			unitCost = (totalValBefore + totalValAdded) / qtyAfter
		} else if req.UnitCost > 0 {
			unitCost = req.UnitCost
		}

		stock.Quantity = qtyAfter
		stock.UnitCost = unitCost
		stock.UpdatedAt = time.Now()

		if err := repos.Stock.UpdateQuantities(ctx, stock.ID, stock.Quantity, stock.Reserved, stock.Quarantine, stock.Damaged); err != nil {
			return err
		}

		totalValue := req.QtyAdjusted * unitCost

		adj = &domain.StockAdjustment{
			ID:          uuid.New(),
			TenantID:    tenantID,
			StockID:     stock.ID,
			ProductID:   stock.ProductID,
			BinID:       stock.BinID,
			Type:        req.Type,
			QtyBefore:   qtyBefore,
			QtyAdjusted: req.QtyAdjusted,
			QtyAfter:    qtyAfter,
			UnitCost:    unitCost,
			TotalValue:  totalValue,
			Reason:      req.Reason,
			PerformedBy: userID,
			CreatedAt:   time.Now(),
		}

		if err := repos.Adjustment.Create(ctx, adj); err != nil {
			return err
		}

		ledgerEntry := &domain.InventoryLedger{
			ID:            uuid.New(),
			TenantID:      tenantID,
			WarehouseID:   stock.WarehouseID,
			BinID:         stock.BinID,
			ProductID:     stock.ProductID,
			LotNumber:     stock.LotNumber,
			MovementType:  string(req.Type),
			ReferenceType: "ADJUSTMENT",
			ReferenceID:   adj.ID,
			QtyChange:     req.QtyAdjusted,
			NewQty:        qtyAfter,
			UnitCost:      unitCost,
			TotalCost:     totalValue,
			CreatedBy:     userID,
			CreatedAt:     time.Now(),
		}

		return repos.Ledger.CreateEntry(ctx, ledgerEntry)
	})

	if err != nil {
		return nil, err
	}
	return adj, nil
}

func (s *warehouseService) RevertAdjustment(ctx context.Context, tenantID, userID uuid.UUID, req domain.RevertAdjustmentRequest) error {
	adjID, err := uuid.Parse(req.AdjustmentID)
	if err != nil {
		return errors.New("invalid adjustment_id")
	}

	return s.repo.ExecTx(ctx, func(repos *repository.Repositories) error {
		originalAdj, err := repos.Adjustment.GetByID(ctx, tenantID, adjID)
		if err != nil {
			return err
		}

		returnAdjustmentReq := domain.CreateAdjustmentRequest{
			StockID:     originalAdj.StockID.String(),
			Type:        domain.AdjCorrection,
			QtyAdjusted: -originalAdj.QtyAdjusted,
			UnitCost:    originalAdj.UnitCost,
			Reason:      fmt.Sprintf("REVERSION [%s]: %s", originalAdj.ID, req.Reason),
		}

		stock, err := repos.Stock.GetForUpdate(ctx, tenantID, originalAdj.StockID)
		if err != nil {
			return err
		}

		qtyBefore := stock.Quantity
		qtyAfter := qtyBefore + returnAdjustmentReq.QtyAdjusted
		if qtyAfter < 0 {
			return errors.New("reversion cannot be processed: resulting stock would be negative")
		}

		stock.Quantity = qtyAfter
		if err := repos.Stock.UpdateQuantities(ctx, stock.ID, stock.Quantity, stock.Reserved, stock.Quarantine, stock.Damaged); err != nil {
			return err
		}

		revertAdj := &domain.StockAdjustment{
			ID:           uuid.New(),
			TenantID:     tenantID,
			StockID:      stock.ID,
			ProductID:    stock.ProductID,
			BinID:        stock.BinID,
			Type:         domain.AdjCorrection,
			QtyBefore:    qtyBefore,
			QtyAdjusted:  returnAdjustmentReq.QtyAdjusted,
			QtyAfter:     qtyAfter,
			UnitCost:     originalAdj.UnitCost,
			TotalValue:   returnAdjustmentReq.QtyAdjusted * originalAdj.UnitCost,
			Reason:       returnAdjustmentReq.Reason,
			RevertedFrom: &originalAdj.ID,
			PerformedBy:  userID,
			CreatedAt:    time.Now(),
		}

		if err := repos.Adjustment.Create(ctx, revertAdj); err != nil {
			return err
		}

		ledgerEntry := &domain.InventoryLedger{
			ID:            uuid.New(),
			TenantID:      tenantID,
			WarehouseID:   stock.WarehouseID,
			BinID:         stock.BinID,
			ProductID:     stock.ProductID,
			LotNumber:     stock.LotNumber,
			MovementType:  "REVERSION",
			ReferenceType: "ADJUSTMENT_REVERSION",
			ReferenceID:   revertAdj.ID,
			QtyChange:     returnAdjustmentReq.QtyAdjusted,
			NewQty:        qtyAfter,
			UnitCost:      originalAdj.UnitCost,
			TotalCost:     returnAdjustmentReq.QtyAdjusted * originalAdj.UnitCost,
			CreatedBy:     userID,
			CreatedAt:     time.Now(),
		}

		return repos.Ledger.CreateEntry(ctx, ledgerEntry)
	})
}

// --- Transfers Management ---

func (s *warehouseService) InitiateTransfer(ctx context.Context, tenantID, userID uuid.UUID, req domain.InitiateTransferRequest) (*domain.TransferLog, error) {
	prodID, err := uuid.Parse(req.ProductID)
	if err != nil {
		return nil, errors.New("invalid product_id")
	}
	srcBinID, err := uuid.Parse(req.SourceBinID)
	if err != nil {
		return nil, errors.New("invalid source_bin_id")
	}
	dstBinID, err := uuid.Parse(req.DestBinID)
	if err != nil {
		return nil, errors.New("invalid dest_bin_id")
	}

	var transfer *domain.TransferLog

	err = s.repo.ExecTx(ctx, func(repos *repository.Repositories) error {
		srcStock, err := repos.Stock.GetByLocationAndLot(ctx, tenantID, prodID, srcBinID, "")
		if err != nil {
			return fmt.Errorf("source stock not found: %w", err)
		}

		if srcStock.Available < req.Quantity {
			return domain.ErrInsufficientStock
		}

		// Reservar el stock en la ubicación de origen
		srcStock.Reserved += req.Quantity
		if err := repos.Stock.UpdateQuantities(ctx, srcStock.ID, srcStock.Quantity, srcStock.Reserved, srcStock.Quarantine, srcStock.Damaged); err != nil {
			return err
		}

		now := time.Now()
		transfer = &domain.TransferLog{
			ID:          uuid.New(),
			TenantID:    tenantID,
			ProductID:   prodID,
			SourceBinID: srcBinID,
			DestBinID:   dstBinID,
			Quantity:    req.Quantity,
			Status:      domain.TransferInTransit,
			InitiatedBy: userID,
			DepartedAt:  &now,
			Metadata:    req.Metadata,
			CreatedAt:   now,
			UpdatedAt:   now,
		}

		return repos.Transfer.Create(ctx, transfer)
	})

	if err != nil {
		return nil, err
	}
	return transfer, nil
}

func (s *warehouseService) ConfirmTransfer(ctx context.Context, tenantID, userID, transferID uuid.UUID) error {
	return s.repo.ExecTx(ctx, func(repos *repository.Repositories) error {
		transfer, err := repos.Transfer.GetForUpdate(ctx, tenantID, transferID)
		if err != nil {
			return err
		}

		if transfer.Status != domain.TransferInTransit {
			return domain.ErrTransferState
		}

		srcStock, err := repos.Stock.GetByLocationAndLot(ctx, tenantID, transfer.ProductID, transfer.SourceBinID, transfer.LotNumber)
		if err != nil {
			return err
		}

		// Descontar la reserva y el stock físico de origen
		srcStock.Quantity -= transfer.Quantity
		srcStock.Reserved -= transfer.Quantity
		if err := repos.Stock.UpdateQuantities(ctx, srcStock.ID, srcStock.Quantity, srcStock.Reserved, srcStock.Quarantine, srcStock.Damaged); err != nil {
			return err
		}

		// Registrar salida en el Kardex para el origen
		if err := repos.Ledger.CreateEntry(ctx, &domain.InventoryLedger{
			ID:            uuid.New(),
			TenantID:      tenantID,
			WarehouseID:   srcStock.WarehouseID,
			BinID:         transfer.SourceBinID,
			ProductID:     transfer.ProductID,
			LotNumber:     transfer.LotNumber,
			MovementType:  "TRANSFER_OUT",
			ReferenceType: "TRANSFER",
			ReferenceID:   transfer.ID,
			QtyChange:     -transfer.Quantity,
			NewQty:        srcStock.Quantity,
			UnitCost:      srcStock.UnitCost,
			TotalCost:     -transfer.Quantity * srcStock.UnitCost,
			CreatedBy:     userID,
			CreatedAt:     time.Now(),
		}); err != nil {
			return err
		}

		// Upsert del stock en el destino (crea o incrementa el nivel)
		dstBin, err := repos.Bin.GetByID(ctx, tenantID, transfer.DestBinID)
		if err != nil {
			return err
		}

		dstStock := &domain.StockLevel{
			ID:          uuid.New(),
			TenantID:    tenantID,
			WarehouseID: dstBin.WarehouseID,
			ProductID:   transfer.ProductID,
			BinID:       transfer.DestBinID,
			LotNumber:   transfer.LotNumber,
			Quantity:    transfer.Quantity,
			UnitCost:    srcStock.UnitCost,
		}

		if err := repos.Stock.Upsert(ctx, dstStock); err != nil {
			return err
		}

		// Registrar entrada en el Kardex para el destino
		if err := repos.Ledger.CreateEntry(ctx, &domain.InventoryLedger{
			ID:            uuid.New(),
			TenantID:      tenantID,
			WarehouseID:   dstBin.WarehouseID,
			BinID:         transfer.DestBinID,
			ProductID:     transfer.ProductID,
			LotNumber:     transfer.LotNumber,
			MovementType:  "TRANSFER_IN",
			ReferenceType: "TRANSFER",
			ReferenceID:   transfer.ID,
			QtyChange:     transfer.Quantity,
			NewQty:        transfer.Quantity,
			UnitCost:      srcStock.UnitCost,
			TotalCost:     transfer.Quantity * srcStock.UnitCost,
			CreatedBy:     userID,
			CreatedAt:     time.Now(),
		}); err != nil {
			return err
		}

		transfer.Status = domain.TransferArrived
		transfer.ConfirmedBy = &userID

		return repos.Transfer.UpdateStatus(ctx, transfer.ID, domain.TransferArrived, &userID, transfer.Metadata)
	})
}
func (s *warehouseService) RevertTransfer(ctx context.Context, tenantID, userID uuid.UUID, req domain.RevertTransferRequest) error {
	transferID, err := uuid.Parse(req.TransferID)
	if err != nil {
		return errors.New("invalid transfer_id")
	}

	return s.repo.ExecTx(ctx, func(repos *repository.Repositories) error {
		transfer, err := repos.Transfer.GetForUpdate(ctx, tenantID, transferID)
		if err != nil {
			return err
		}

		if transfer.Status == domain.TransferInTransit {
			srcStock, err := repos.Stock.GetByLocationAndLot(ctx, tenantID, transfer.ProductID, transfer.SourceBinID, transfer.LotNumber)
			if err != nil {
				return err
			}

			srcStock.Reserved -= transfer.Quantity
			if srcStock.Reserved < 0 {
				srcStock.Reserved = 0
			}
			if err := repos.Stock.UpdateQuantities(ctx, srcStock.ID, srcStock.Quantity, srcStock.Reserved, srcStock.Quarantine, srcStock.Damaged); err != nil {
				return err
			}

			transfer.Status = domain.TransferCancelled
			return repos.Transfer.UpdateStatus(ctx, transfer.ID, domain.TransferCancelled, &userID, transfer.Metadata)
		}

		if transfer.Status == domain.TransferArrived {
			reverseReq := domain.InitiateTransferRequest{
				ProductID:   transfer.ProductID.String(),
				SourceBinID: transfer.DestBinID.String(),
				DestBinID:   transfer.SourceBinID.String(),
				Quantity:    transfer.Quantity,
				Metadata: map[string]any{
					"reverted_from_transfer_id": transfer.ID,
					"reason":                    req.Reason,
				},
			}

			dstStock, err := repos.Stock.GetByLocationAndLot(ctx, tenantID, transfer.ProductID, transfer.DestBinID, transfer.LotNumber)
			if err != nil || dstStock.Available < transfer.Quantity {
				return errors.New("insufficient stock in destination bin to process transfer reversion")
			}

			dstStock.Quantity -= transfer.Quantity
			if err := repos.Stock.UpdateQuantities(ctx, dstStock.ID, dstStock.Quantity, dstStock.Reserved, dstStock.Quarantine, dstStock.Damaged); err != nil {
				return err
			}

			srcStock, err := repos.Stock.GetByLocationAndLot(ctx, tenantID, transfer.ProductID, transfer.SourceBinID, transfer.LotNumber)
			if err != nil {
				return err
			}

			srcStock.Quantity += transfer.Quantity
			if err := repos.Stock.UpdateQuantities(ctx, srcStock.ID, srcStock.Quantity, srcStock.Reserved, srcStock.Quarantine, srcStock.Damaged); err != nil {
				return err
			}

			now := time.Now()
			revLog := &domain.TransferLog{
				ID:          uuid.New(),
				TenantID:    tenantID,
				ProductID:   transfer.ProductID,
				SourceBinID: transfer.DestBinID,
				DestBinID:   transfer.SourceBinID,
				Quantity:    transfer.Quantity,
				Status:      domain.TransferArrived,
				InitiatedBy: userID,
				ConfirmedBy: &userID,
				DepartedAt:  &now,
				ArrivedAt:   &now,
				Metadata:    reverseReq.Metadata,
				CreatedAt:   now,
				UpdatedAt:   now,
			}

			if err := repos.Transfer.Create(ctx, revLog); err != nil {
				return err
			}

			transfer.Status = domain.TransferReverted
			return repos.Transfer.UpdateStatus(ctx, transfer.ID, domain.TransferReverted, &userID, transfer.Metadata)
		}

		return domain.ErrTransferState
	})
}

// --- Transfer Operations (Missing) ---

func (s *warehouseService) GetTransferByID(ctx context.Context, tenantID, transferID uuid.UUID) (*domain.TransferLog, error) {
	var transfer *domain.TransferLog
	err := s.repo.ExecTx(ctx, func(repos *repository.Repositories) error {
		var err error
		transfer, err = repos.Transfer.GetByID(ctx, tenantID, transferID)
		return err
	})
	if err != nil {
		return nil, err
	}
	return transfer, nil
}

func (s *warehouseService) ListTransfers(ctx context.Context, filter domain.TransferFilter) ([]*domain.TransferLog, int64, error) {
	var transfers []*domain.TransferLog
	var total int64

	err := s.repo.ExecTx(ctx, func(repos *repository.Repositories) error {
		var err error
		transfers, total, err = repos.Transfer.List(ctx, filter)
		return err
	})
	if err != nil {
		return nil, 0, err
	}

	return transfers, total, nil
}

// --- Inventory & Stock Operations ---

func (s *warehouseService) GetStockByID(ctx context.Context, tenantID, stockID uuid.UUID) (*domain.StockLevel, error) {
	var stock *domain.StockLevel
	err := s.repo.ExecTx(ctx, func(repos *repository.Repositories) error {
		var err error
		stock, err = repos.Stock.GetByID(ctx, tenantID, stockID)
		return err
	})
	return stock, err
}

func (s *warehouseService) UpdateWarehouse(ctx context.Context, tenantID, warehouseID uuid.UUID, req domain.UpdateWarehouseRequest) (*domain.Warehouse, error) {
	// 1. Verificar si la bodega existe y pertenece al tenant
	var wh *domain.Warehouse
	err := s.repo.ExecTx(ctx, func(repos *repository.Repositories) error {
		var err error
		wh, err = repos.Warehouse.GetByID(ctx, tenantID, warehouseID)
		return err
	})

	if err != nil {
		return nil, err
	}
	if wh == nil {
		return nil, errors.New("warehouse not found")
	}

	// 2. Actualizar campos
	wh.Code = req.Code
	wh.Name = req.Name
	wh.Address = req.Address
	wh.CostingMethod = req.CostingMethod
	if req.IsActive != nil {
		wh.IsActive = *req.IsActive
	}
	wh.UpdatedAt = time.Now()

	// 3. Persistir cambios usando el repositorio
	err = s.repo.ExecTx(ctx, func(repos *repository.Repositories) error {
		return repos.Warehouse.Update(ctx, wh)
	})

	if err != nil {
		return nil, err
	}

	return wh, nil
}
