package service

import (
	"context"

	"warehouse-service/internal/domain"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type WarehouseService interface {
	// Warehouse Operations
	CreateWarehouse(ctx context.Context, tenantID uuid.UUID, req domain.CreateWarehouseRequest) (*domain.Warehouse, error)
	GetWarehouseByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.Warehouse, error)
	ListWarehouses(ctx context.Context, filter domain.WarehouseFilter) ([]domain.Warehouse, int64, error)

	// Zone & Bin Operations
	CreateZone(ctx context.Context, tenantID uuid.UUID, req domain.CreateZoneRequest) (*domain.Zone, error)
	CreateBin(ctx context.Context, tenantID uuid.UUID, req domain.CreateBinRequest) (*domain.Bin, error)
	ListBins(ctx context.Context, filter domain.BinFilter) ([]domain.Bin, int64, error)

	// Inventory Operations
	GetStock(ctx context.Context, tenantID, stockID uuid.UUID) (*domain.StockLevel, error)
	ListStock(ctx context.Context, filter domain.StockFilter) ([]domain.StockLevel, int64, error)
	AdjustStock(ctx context.Context, tenantID, userID uuid.UUID, req domain.CreateAdjustmentRequest) (*domain.StockAdjustment, error)
	RevertAdjustment(ctx context.Context, tenantID, userID uuid.UUID, req domain.RevertAdjustmentRequest) (*domain.StockAdjustment, error)

	// Transfers
	InitiateTransfer(ctx context.Context, tenantID, userID uuid.UUID, req domain.InitiateTransferRequest) (*domain.TransferLog, error)
	ConfirmTransfer(ctx context.Context, tenantID, userID, transferID uuid.UUID) (*domain.TransferLog, error)
	RevertTransfer(ctx context.Context, tenantID, userID uuid.UUID, req domain.RevertTransferRequest) (*domain.TransferLog, error)
}

type JWTClaims struct {
	UserID      uuid.UUID `json:"user_id"`
	TenantID    uuid.UUID `json:"tenant_id"`
	Role        string    `json:"role"`
	AllowedApps []string  `json:"allowed_apps"` // ej: ["inventory", "billing"]
	Permissions []string  `json:"permissions"`  // ej: ["inventory:read", "billing:write"]
	jwt.RegisteredClaims
}
