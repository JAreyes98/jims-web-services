package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"purchase-service/internal/domain"
	"strings"
	"time"

	"github.com/google/uuid"
)

type ctxKey string

const (
	authTokenContextKey ctxKey = "auth_bearer_token"
	userIDContextKey    ctxKey = "user_id"
)

func WithBearerToken(ctx context.Context, token string) context.Context {
	return context.WithValue(ctx, authTokenContextKey, token)
}

func WithUserID(ctx context.Context, userID uuid.UUID) context.Context {
	return context.WithValue(ctx, userIDContextKey, userID)
}

type HTTPWarehouseClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewHTTPWarehouseClient(baseURL string, timeout time.Duration) *HTTPWarehouseClient {
	trimmed := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if !strings.HasSuffix(trimmed, "/warehouse/api/v1") {
		trimmed = trimmed + "/warehouse/api/v1"
	}

	if timeout <= 0 {
		timeout = 5 * time.Second
	}

	return &HTTPWarehouseClient{
		baseURL: trimmed,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

type warehouseSummary struct {
	ID       uuid.UUID `json:"id"`
	TenantID uuid.UUID `json:"tenant_id"`
	Code     string    `json:"code"`
	IsActive bool      `json:"is_active"`
}

type binSummary struct {
	ID          uuid.UUID `json:"id"`
	WarehouseID uuid.UUID `json:"warehouse_id"`
	ZoneID      uuid.UUID `json:"zone_id"`
	TenantID    uuid.UUID `json:"tenant_id"`
	Code        string    `json:"code"`
	IsActive    bool      `json:"is_active"`
}

type stockLevelDTO struct {
	ID        uuid.UUID `json:"id"`
	ProductID uuid.UUID `json:"product_id"`
	BinID     uuid.UUID `json:"bin_id"`
	LotNumber string    `json:"lot_number"`
	Quantity  float64   `json:"quantity"`
	UnitCost  float64   `json:"unit_cost"`
}

type adjustStockPayload struct {
	StockID     string  `json:"stock_id,omitempty"`
	ProductID   string  `json:"product_id,omitempty"`
	BinID       string  `json:"bin_id,omitempty"`
	Type        string  `json:"type"`
	QtyAdjusted float64 `json:"qty_adjusted"`
	UnitCost    float64 `json:"unit_cost"`
	Reason      string  `json:"reason"`
}

func (c *HTTPWarehouseClient) newRequest(ctx context.Context, method, path string, tenantID uuid.UUID, body any) (*http.Request, error) {
	var bodyReader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshal request payload: %w", err)
		}
		bodyReader = bytes.NewReader(raw)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("create http request: %w", err)
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	if tenantID != uuid.Nil {
		req.Header.Set("X-Tenant-ID", tenantID.String())
	}
	if token, ok := ctx.Value(authTokenContextKey).(string); ok && token != "" {
		if strings.HasPrefix(strings.ToLower(token), "bearer ") {
			req.Header.Set("Authorization", token)
		} else {
			req.Header.Set("Authorization", "Bearer "+token)
		}
	}
	if uid, ok := ctx.Value(userIDContextKey).(uuid.UUID); ok && uid != uuid.Nil {
		req.Header.Set("X-User-ID", uid.String())
	}

	return req, nil
}

func (c *HTTPWarehouseClient) doJSON(req *http.Request, out any) error {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("warehouse request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read warehouse response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg := strings.TrimSpace(string(respBody))
		if msg == "" {
			msg = http.StatusText(resp.StatusCode)
		}
		if resp.StatusCode == http.StatusNotFound {
			return fmt.Errorf("%w: %s", domain.ErrNotFound, msg)
		}
		if resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusUnprocessableEntity {
			return fmt.Errorf("%w: %s", domain.ErrValidation, msg)
		}
		return fmt.Errorf("warehouse returned status %d: %s", resp.StatusCode, msg)
	}

	if out != nil && len(respBody) > 0 {
		if err := json.Unmarshal(respBody, out); err != nil {
			return fmt.Errorf("decode warehouse response: %w", err)
		}
	}

	return nil
}

func (c *HTTPWarehouseClient) GetWarehouseByID(ctx context.Context, tenantID, warehouseID uuid.UUID) (*warehouseSummary, error) {
	req, err := c.newRequest(ctx, http.MethodGet, "/warehouses/"+warehouseID.String(), tenantID, nil)
	if err != nil {
		return nil, err
	}
	var out warehouseSummary
	if err := c.doJSON(req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *HTTPWarehouseClient) GetBinByID(ctx context.Context, tenantID, binID uuid.UUID) (*binSummary, error) {
	req, err := c.newRequest(ctx, http.MethodGet, "/bins/"+binID.String(), tenantID, nil)
	if err != nil {
		return nil, err
	}
	var out binSummary
	if err := c.doJSON(req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *HTTPWarehouseClient) ListStock(ctx context.Context, tenantID, warehouseID uuid.UUID) ([]stockLevelDTO, error) {
	q := url.Values{}
	q.Set("warehouse_id", warehouseID.String())
	req, err := c.newRequest(ctx, http.MethodGet, "/stock?"+q.Encode(), tenantID, nil)
	if err != nil {
		return nil, err
	}
	var out []stockLevelDTO
	if err := c.doJSON(req, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *HTTPWarehouseClient) AdjustStock(ctx context.Context, tenantID uuid.UUID, payload adjustStockPayload) error {
	req, err := c.newRequest(ctx, http.MethodPost, "/stock/adjustments", tenantID, payload)
	if err != nil {
		return err
	}
	return c.doJSON(req, nil)
}

func (c *HTTPWarehouseClient) RecordGoodsReceipt(ctx context.Context, payload WarehouseReceiptPayload) error {
	if payload.TenantID == uuid.Nil {
		return fmt.Errorf("%w: tenant_id is required for warehouse sync", domain.ErrValidation)
	}
	if payload.WarehouseID == uuid.Nil {
		return fmt.Errorf("%w: warehouse_id is required for warehouse sync", domain.ErrValidation)
	}
	if len(payload.Items) == 0 {
		return fmt.Errorf("%w: no items to record in warehouse", domain.ErrValidation)
	}

	reqCtx := ctx
	if payload.ReceivedBy != uuid.Nil {
		reqCtx = WithUserID(reqCtx, payload.ReceivedBy)
	}

	wh, err := c.GetWarehouseByID(reqCtx, payload.TenantID, payload.WarehouseID)
	if err != nil {
		return err
	}
	if !wh.IsActive {
		return fmt.Errorf("%w: warehouse %s is inactive", domain.ErrValidation, payload.WarehouseID)
	}

	stocks, err := c.ListStock(reqCtx, payload.TenantID, payload.WarehouseID)
	if err != nil {
		return err
	}

	stockByProductBin := make(map[string]stockLevelDTO, len(stocks))
	for _, st := range stocks {
		key := st.ProductID.String() + ":" + st.BinID.String()
		stockByProductBin[key] = st
	}

	for _, item := range payload.Items {
		binInfo, err := c.GetBinByID(reqCtx, payload.TenantID, item.BinID)
		if err != nil {
			return err
		}
		if binInfo.WarehouseID != payload.WarehouseID {
			return fmt.Errorf("%w: bin %s does not belong to warehouse %s", domain.ErrValidation, item.BinID, payload.WarehouseID)
		}
		if !binInfo.IsActive {
			return fmt.Errorf("%w: bin %s is inactive", domain.ErrValidation, item.BinID)
		}

		adjPayload := adjustStockPayload{
			Type:        "initial_load",
			QtyAdjusted: item.QtyReceived,
			UnitCost:    item.UnitCost,
			Reason:      fmt.Sprintf("GoodsReceipt %s (GR:%s, PO:%s)", payload.ReceiptNumber, payload.GoodsReceiptID, payload.PurchaseOrderID),
		}

		key := item.ProductID.String() + ":" + item.BinID.String()
		if existingStock, ok := stockByProductBin[key]; ok && existingStock.ID != uuid.Nil {
			adjPayload.StockID = existingStock.ID.String()
		} else {
			adjPayload.ProductID = item.ProductID.String()
			adjPayload.BinID = item.BinID.String()
		}

		if err := c.AdjustStock(reqCtx, payload.TenantID, adjPayload); err != nil {
			return err
		}
	}

	return nil
}
