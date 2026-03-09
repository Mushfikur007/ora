package inventory

import "time"

// Product represents an inventory product.
type Product struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	SKU         string    `json:"sku"`
	Description string    `json:"description,omitempty"`
	Price       float64   `json:"price"`
	CostPrice   float64   `json:"cost_price,omitempty"`
	StockQty    int       `json:"stock_qty"`
	Unit        string    `json:"unit"`
	Category    string    `json:"category,omitempty"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// CreateProductInput is the request body for creating a product.
type CreateProductInput struct {
	Name         string  `json:"name"`
	SKU          string  `json:"sku"`
	Description  string  `json:"description,omitempty"`
	Price        float64 `json:"price"`
	CostPrice    float64 `json:"cost_price,omitempty"`
	InitialStock int     `json:"initial_stock"`
	Unit         string  `json:"unit,omitempty"`
	Category     string  `json:"category,omitempty"`
}

// UpdateProductInput allows partial updates.
type UpdateProductInput struct {
	Name        *string  `json:"name,omitempty"`
	Description *string  `json:"description,omitempty"`
	Price       *float64 `json:"price,omitempty"`
	CostPrice   *float64 `json:"cost_price,omitempty"`
	Category    *string  `json:"category,omitempty"`
	Status      *string  `json:"status,omitempty"`
	Unit        *string  `json:"unit,omitempty"`
}

// StockAdjustmentInput adjusts stock levels.
type StockAdjustmentInput struct {
	Adjustment int    `json:"adjustment"`
	Reason     string `json:"reason"`
}

// DashboardStatsResponse is returned by the dashboard stats endpoint.
type DashboardStatsResponse struct {
	TotalProducts   int            `json:"total_products"`
	ActiveProducts  int            `json:"active_products"`
	TotalStockValue float64        `json:"total_stock_value"`
	LowStockCount   int            `json:"low_stock_count"`
	LowStockItems   []LowStockItem `json:"low_stock_items,omitempty"`
}

// LowStockItem is a product with stock below the threshold.
type LowStockItem struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	SKU      string `json:"sku"`
	StockQty int    `json:"stock_qty"`
}
