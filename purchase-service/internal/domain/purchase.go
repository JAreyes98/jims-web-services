package domain

import (
	"time"

	"github.com/google/uuid"
)

type POStatus string
type ReceiptStatus string

const (
	POStatusDraft     POStatus = "DRAFT"
	POStatusApproved  POStatus = "APPROVED"
	POStatusPartial   POStatus = "PARTIALLY_RECEIVED"
	POStatusCompleted POStatus = "COMPLETED"
	POStatusCancelled POStatus = "CANCELLED"

	ReceiptStatusPending   ReceiptStatus = "PENDING"
	ReceiptStatusCompleted ReceiptStatus = "COMPLETED"
	ReceiptStatusCancelled ReceiptStatus = "CANCELLED"
)

// Supplier
type Supplier struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID  uuid.UUID `gorm:"type:uuid;index;not null" json:"tenant_id"`
	Code      string    `gorm:"type:varchar(50);not null" json:"code"`
	Name      string    `gorm:"type:varchar(150);not null" json:"name"`
	TaxID     string    `gorm:"type:varchar(50)" json:"tax_id"`
	Email     string    `gorm:"type:varchar(100)" json:"email"`
	Phone     string    `gorm:"type:varchar(50)" json:"phone"`
	IsActive  bool      `gorm:"default:true" json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// PurchaseOrder
type PurchaseOrder struct {
	ID           uuid.UUID           `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID     uuid.UUID           `gorm:"type:uuid;index;not null" json:"tenant_id"`
	SupplierID   uuid.UUID           `gorm:"type:uuid;not null;index" json:"supplier_id"`
	WarehouseID  uuid.UUID           `gorm:"type:uuid;not null" json:"warehouse_id"`
	OrderNumber  string              `gorm:"type:varchar(50);not null" json:"order_number"`
	Status       POStatus            `gorm:"type:varchar(30);default:'DRAFT'" json:"status"`
	OrderDate    time.Time           `json:"order_date"`
	ExpectedDate *time.Time          `json:"expected_date,omitempty"`
	TotalAmount  float64             `gorm:"type:numeric(15,4);default:0" json:"total_amount"`
	Items        []PurchaseOrderItem `gorm:"foreignKey:PurchaseOrderID;constraint:OnDelete:CASCADE" json:"items,omitempty"`
	Supplier     *Supplier           `gorm:"foreignKey:SupplierID" json:"supplier,omitempty"`
	CreatedAt    time.Time           `json:"created_at"`
	UpdatedAt    time.Time           `json:"updated_at"`
}

// PurchaseOrderItem
type PurchaseOrderItem struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	PurchaseOrderID uuid.UUID `gorm:"type:uuid;index;not null" json:"purchase_order_id"`
	ProductID       uuid.UUID `gorm:"type:uuid;not null" json:"product_id"`
	QtyOrdered      float64   `gorm:"type:numeric(12,4);not null" json:"qty_ordered"`
	QtyReceived     float64   `gorm:"type:numeric(12,4);default:0" json:"qty_received"`
	UnitPrice       float64   `gorm:"type:numeric(15,4);not null" json:"unit_price"`
	TotalPrice      float64   `gorm:"type:numeric(15,4);not null" json:"total_price"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// GoodsReceipt
type GoodsReceipt struct {
	ID              uuid.UUID          `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID        uuid.UUID          `gorm:"type:uuid;index;not null" json:"tenant_id"`
	PurchaseOrderID uuid.UUID          `gorm:"type:uuid;index;not null" json:"purchase_order_id"`
	WarehouseID     uuid.UUID          `gorm:"type:uuid;not null" json:"warehouse_id"`
	ReceiptNumber   string             `gorm:"type:varchar(50);not null" json:"receipt_number"`
	Status          ReceiptStatus      `gorm:"type:varchar(30);default:'PENDING'" json:"status"`
	ReceivedBy      uuid.UUID          `gorm:"type:uuid;not null" json:"received_by"`
	Notes           string             `gorm:"type:text" json:"notes,omitempty"`
	Items           []GoodsReceiptItem `gorm:"foreignKey:GoodsReceiptID;constraint:OnDelete:CASCADE" json:"items,omitempty"`
	CreatedAt       time.Time          `json:"created_at"`
	UpdatedAt       time.Time          `json:"updated_at"`
}

// GoodsReceiptItem
type GoodsReceiptItem struct {
	ID             uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	GoodsReceiptID uuid.UUID  `gorm:"type:uuid;index;not null" json:"goods_receipt_id"`
	ProductID      uuid.UUID  `gorm:"type:uuid;not null" json:"product_id"`
	BinID          uuid.UUID  `gorm:"type:uuid;not null" json:"bin_id"`
	QtyReceived    float64    `gorm:"type:numeric(12,4);not null" json:"qty_received"`
	UnitCost       float64    `gorm:"type:numeric(15,4);not null" json:"unit_cost"`
	BatchNumber    string     `gorm:"type:varchar(50)" json:"batch_number,omitempty"`
	ExpirationDate *time.Time `json:"expiration_date,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}
