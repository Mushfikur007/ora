// Package inventory implements the inventory management addon for ORA ERP.
//
// It provides product catalog, stock tracking, and inventory dashboard
// with multi-tenant isolation, event-driven updates, RBAC permissions,
// and integrated UI extensions.
//
// This module registers itself automatically via init().
// To include it, simply import: _ "ora-erp/addons/inventory"
package inventory

import (
	"context"

	"ora-erp/kernel/pkg/sdk"
)

func init() {
	sdk.Register(&InventoryModule{})
}

// InventoryModule implements sdk.Module and sdk.LifecycleModule.
type InventoryModule struct {
	svc *InventoryService
	api *InventoryAPI
}

// Manifest returns module identity.
func (m *InventoryModule) Manifest() sdk.Manifest {
	return sdk.Manifest{
		Name:        "inventory",
		Version:     "1.0.0",
		Description: "Inventory management — products, stock levels, warehouses, and supply chain tracking",
		Author:      "ORA Team",
		Settings: []sdk.SettingDef{
			{Key: "low_stock_threshold", Type: "int", Default: "10", Label: "Low Stock Threshold", Description: "Alert when stock falls below this number"},
			{Key: "enable_auto_reorder", Type: "bool", Default: "false", Label: "Auto Reorder", Description: "Automatically create purchase orders for low-stock items"},
			{Key: "default_warehouse", Type: "string", Default: "main", Label: "Default Warehouse", Description: "Default warehouse for new products"},
		},
	}
}

// Init sets up routes, events, permissions, and UI extensions.
func (m *InventoryModule) Init(ctx *sdk.ModuleContext) error {
	m.svc = NewInventoryService(ctx)
	m.api = NewInventoryAPI(ctx, m.svc)

	r := ctx.Router()

	// Product CRUD
	r.GET("/products", m.api.ListProducts, sdk.WithPermission("inventory.products.read"))
	r.POST("/products", m.api.CreateProduct, sdk.WithPermission("inventory.products.write"))
	r.GET("/products/{id}", m.api.GetProduct, sdk.WithPermission("inventory.products.read"))
	r.PUT("/products/{id}", m.api.UpdateProduct, sdk.WithPermission("inventory.products.write"))
	r.DELETE("/products/{id}", m.api.DeleteProduct, sdk.WithPermission("inventory.products.delete"))

	// Stock operations
	r.POST("/products/{id}/stock", m.api.AdjustStock, sdk.WithPermission("inventory.stock.write"))

	// Dashboard
	r.GET("/dashboard/stats", m.api.DashboardStats, sdk.WithPermission("inventory.dashboard.read"))

	// Permissions
	ctx.Permissions().DeclareGroup("inventory.products",
		"read", "View product catalog",
		"write", "Create and edit products",
		"delete", "Remove products from catalog",
	)
	ctx.Permissions().DeclareGroup("inventory.stock",
		"read", "View stock levels",
		"write", "Adjust stock quantities",
	)
	ctx.Permissions().Declare("inventory.dashboard.read", "View inventory dashboard")
	ctx.Permissions().Declare("inventory.admin", "Full inventory administration")

	// Events
	ctx.Events().Subscribe("order.completed", m.onOrderCompleted)
	ctx.Events().Subscribe("order.cancelled", m.onOrderCancelled)

	// UI Extensions
	ctx.UI().AddMenuItem(sdk.MenuItem{
		Label: "Inventory",
		Icon:  "package",
		Path:  "/inventory",
		Order: 200,
		Children: []sdk.MenuItem{
			{Label: "Products", Icon: "box", Path: "/inventory/products"},
			{Label: "Stock Levels", Icon: "bar-chart-2", Path: "/inventory/stock"},
			{Label: "Warehouses", Icon: "home", Path: "/inventory/warehouses"},
		},
	})

	ctx.UI().AddPage(sdk.Page{Path: "/inventory/products", Component: "InventoryProductList", Title: "Products"})
	ctx.UI().AddPage(sdk.Page{Path: "/inventory/products/new", Component: "InventoryProductForm", Title: "New Product"})
	ctx.UI().AddPage(sdk.Page{Path: "/inventory/products/{id}", Component: "InventoryProductDetail", Title: "Product Detail"})
	ctx.UI().AddPage(sdk.Page{Path: "/inventory/stock", Component: "InventoryStockView", Title: "Stock Levels"})

	ctx.UI().AddDashboard(sdk.Dashboard{
		ID:      "inventory-overview",
		Title:   "Inventory Overview",
		Widgets: []string{"inventory-total-products", "inventory-low-stock", "inventory-stock-value"},
	})

	ctx.UI().AddWidget(sdk.Widget{ID: "inventory-total-products", Title: "Total Products", Component: "InventoryTotalProductsWidget", Size: "small", Refreshable: true})
	ctx.UI().AddWidget(sdk.Widget{ID: "inventory-low-stock", Title: "Low Stock Alerts", Component: "InventoryLowStockWidget", Size: "medium", Refreshable: true})
	ctx.UI().AddWidget(sdk.Widget{ID: "inventory-stock-value", Title: "Stock Value", Component: "InventoryStockValueWidget", Size: "small", Refreshable: true})

	ctx.UI().AddSettingsPage(sdk.SettingsPage{Path: "/settings/inventory", Title: "Inventory Settings", Component: "InventorySettingsPage"})

	ctx.Log().Info("inventory module initialized")
	return nil
}

// Start runs background tasks. Called after HTTP server is ready.
func (m *InventoryModule) Start(ctx context.Context) error {
	return nil
}

// Stop gracefully shuts down background tasks.
func (m *InventoryModule) Stop(ctx context.Context) error {
	return nil
}

func (m *InventoryModule) onOrderCompleted(ctx context.Context, evt sdk.Event) error {
	m.svc.ctx.Log().Info("order completed — adjusting stock",
		"order_id", evt.Data["order_id"],
		"tenant", evt.TenantID,
	)
	return nil
}

func (m *InventoryModule) onOrderCancelled(ctx context.Context, evt sdk.Event) error {
	m.svc.ctx.Log().Info("order cancelled — restoring stock",
		"order_id", evt.Data["order_id"],
		"tenant", evt.TenantID,
	)
	return nil
}
