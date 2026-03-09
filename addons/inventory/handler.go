package inventory

import (
	"net/http"
	"strconv"

	"ora-erp/kernel/pkg/sdk"
)

// InventoryAPI handles HTTP requests for the inventory module.
type InventoryAPI struct {
	ctx *sdk.ModuleContext
	svc *InventoryService
}

// NewInventoryAPI creates an API handler.
func NewInventoryAPI(ctx *sdk.ModuleContext, svc *InventoryService) *InventoryAPI {
	return &InventoryAPI{ctx: ctx, svc: svc}
}

// ListProducts returns all products for the current tenant.
func (a *InventoryAPI) ListProducts(w http.ResponseWriter, r *http.Request) {
	tenantID := sdk.TenantFromContext(r.Context())
	if tenantID == "" {
		sdk.BadRequest(w, "tenant context required")
		return
	}

	products, err := a.svc.ListProducts(r.Context(), tenantID)
	if err != nil {
		a.ctx.Log().Error("list products failed", "error", err, "tenant", tenantID)
		sdk.InternalError(w, "failed to list products")
		return
	}

	sdk.OK(w, products)
}

// CreateProduct creates a new product.
func (a *InventoryAPI) CreateProduct(w http.ResponseWriter, r *http.Request) {
	tenantID := sdk.TenantFromContext(r.Context())
	if tenantID == "" {
		sdk.BadRequest(w, "tenant context required")
		return
	}

	var input CreateProductInput
	if err := sdk.ReadJSON(r, &input); err != nil {
		sdk.BadRequest(w, "invalid JSON body")
		return
	}

	if input.Name == "" {
		sdk.BadRequest(w, "product name is required")
		return
	}
	if input.SKU == "" {
		sdk.BadRequest(w, "product SKU is required")
		return
	}

	product, err := a.svc.CreateProduct(r.Context(), tenantID, input)
	if err != nil {
		a.ctx.Log().Error("create product failed", "error", err, "tenant", tenantID)
		sdk.InternalError(w, "failed to create product")
		return
	}

	if a.ctx.Events() != nil {
		a.ctx.Events().Publish(r.Context(), "inventory.product.created", map[string]interface{}{
			"product_id": product.ID,
			"name":       product.Name,
			"sku":        product.SKU,
		})
	}

	sdk.Created(w, product)
}

// GetProduct returns a single product.
func (a *InventoryAPI) GetProduct(w http.ResponseWriter, r *http.Request) {
	tenantID := sdk.TenantFromContext(r.Context())
	id := r.PathValue("id")

	product, err := a.svc.GetProduct(r.Context(), tenantID, id)
	if err != nil {
		if err == sdk.ErrNotFound {
			sdk.NotFound(w, "product not found")
			return
		}
		sdk.InternalError(w, "failed to get product")
		return
	}

	sdk.OK(w, product)
}

// UpdateProduct modifies an existing product.
func (a *InventoryAPI) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	tenantID := sdk.TenantFromContext(r.Context())
	id := r.PathValue("id")

	var input UpdateProductInput
	if err := sdk.ReadJSON(r, &input); err != nil {
		sdk.BadRequest(w, "invalid JSON body")
		return
	}

	product, err := a.svc.UpdateProduct(r.Context(), tenantID, id, input)
	if err != nil {
		if err == sdk.ErrNotFound {
			sdk.NotFound(w, "product not found")
			return
		}
		sdk.InternalError(w, "failed to update product")
		return
	}

	if a.ctx.Events() != nil {
		a.ctx.Events().Publish(r.Context(), "inventory.product.updated", map[string]interface{}{
			"product_id": product.ID,
			"name":       product.Name,
		})
	}

	sdk.OK(w, product)
}

// DeleteProduct removes a product.
func (a *InventoryAPI) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	tenantID := sdk.TenantFromContext(r.Context())
	id := r.PathValue("id")

	if err := a.svc.DeleteProduct(r.Context(), tenantID, id); err != nil {
		if err == sdk.ErrNotFound {
			sdk.NotFound(w, "product not found")
			return
		}
		sdk.InternalError(w, "failed to delete product")
		return
	}

	if a.ctx.Events() != nil {
		a.ctx.Events().Publish(r.Context(), "inventory.product.deleted", map[string]interface{}{
			"product_id": id,
		})
	}

	sdk.OK(w, map[string]string{"status": "deleted", "id": id})
}

// AdjustStock modifies the stock level of a product.
func (a *InventoryAPI) AdjustStock(w http.ResponseWriter, r *http.Request) {
	tenantID := sdk.TenantFromContext(r.Context())
	productID := r.PathValue("id")

	var input StockAdjustmentInput
	if err := sdk.ReadJSON(r, &input); err != nil {
		sdk.BadRequest(w, "invalid JSON body")
		return
	}

	if input.Reason == "" {
		sdk.BadRequest(w, "adjustment reason is required")
		return
	}

	product, err := a.svc.AdjustStock(r.Context(), tenantID, productID, input)
	if err != nil {
		if err == sdk.ErrNotFound {
			sdk.NotFound(w, "product not found")
			return
		}
		sdk.InternalError(w, "failed to adjust stock")
		return
	}

	if a.ctx.Events() != nil {
		a.ctx.Events().Publish(r.Context(), "inventory.stock.adjusted", map[string]interface{}{
			"product_id": productID,
			"adjustment": input.Adjustment,
			"new_stock":  product.StockQty,
			"reason":     input.Reason,
		})
	}

	sdk.OK(w, product)
}

// DashboardStats returns aggregate inventory statistics.
func (a *InventoryAPI) DashboardStats(w http.ResponseWriter, r *http.Request) {
	tenantID := sdk.TenantFromContext(r.Context())

	var stats DashboardStatsResponse
	if err := a.ctx.Cache().Get(r.Context(), "dashboard:stats:"+tenantID, &stats); err == nil {
		sdk.OK(w, stats)
		return
	}

	products, err := a.svc.ListProducts(r.Context(), tenantID)
	if err != nil {
		sdk.InternalError(w, "failed to compute stats")
		return
	}

	threshold := 10
	if t, err := strconv.Atoi(a.ctx.Config().GetWithDefault(r.Context(), "low_stock_threshold", "10")); err == nil {
		threshold = t
	}

	stats = computeStats(products, threshold)
	a.ctx.Cache().Set(r.Context(), "dashboard:stats:"+tenantID, stats, 300_000_000_000)

	sdk.OK(w, stats)
}

func computeStats(products []Product, lowStockThreshold int) DashboardStatsResponse {
	stats := DashboardStatsResponse{}
	stats.TotalProducts = len(products)

	for _, p := range products {
		stats.TotalStockValue += p.Price * float64(p.StockQty)
		if p.StockQty <= lowStockThreshold {
			stats.LowStockCount++
			stats.LowStockItems = append(stats.LowStockItems, LowStockItem{
				ID: p.ID, Name: p.Name, SKU: p.SKU, StockQty: p.StockQty,
			})
		}
		if p.Status == "active" {
			stats.ActiveProducts++
		}
	}

	return stats
}
