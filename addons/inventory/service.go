package inventory

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"ora-erp/kernel/pkg/sdk"
)

// InventoryService contains business logic.
type InventoryService struct {
	ctx *sdk.ModuleContext
}

// NewInventoryService creates a new service.
func NewInventoryService(ctx *sdk.ModuleContext) *InventoryService {
	return &InventoryService{ctx: ctx}
}

func (s *InventoryService) products(tenantID string) *sdk.Collection {
	return s.ctx.Store().ForTenant(tenantID).Collection("products")
}

// ListProducts returns all products for a tenant.
func (s *InventoryService) ListProducts(ctx context.Context, tenantID string) ([]Product, error) {
	col := s.products(tenantID)
	ids, err := col.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list product IDs: %w", err)
	}

	products := make([]Product, 0, len(ids))
	for _, id := range ids {
		var p Product
		if err := col.Get(ctx, id, &p); err != nil {
			continue
		}
		products = append(products, p)
	}
	return products, nil
}

// GetProduct retrieves a product by ID.
func (s *InventoryService) GetProduct(ctx context.Context, tenantID, id string) (*Product, error) {
	var p Product
	if err := s.products(tenantID).Get(ctx, id, &p); err != nil {
		return nil, err
	}
	return &p, nil
}

// CreateProduct creates a new product.
func (s *InventoryService) CreateProduct(ctx context.Context, tenantID string, input CreateProductInput) (*Product, error) {
	now := time.Now().UTC()

	product := Product{
		ID:          uuid.New().String(),
		Name:        input.Name,
		SKU:         input.SKU,
		Description: input.Description,
		Price:       input.Price,
		CostPrice:   input.CostPrice,
		StockQty:    input.InitialStock,
		Unit:        input.Unit,
		Category:    input.Category,
		Status:      "active",
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if product.Unit == "" {
		product.Unit = "pcs"
	}

	if err := s.products(tenantID).Set(ctx, product.ID, product); err != nil {
		return nil, fmt.Errorf("store product: %w", err)
	}

	s.ctx.Log().Info("product created", "id", product.ID, "sku", product.SKU, "tenant", tenantID)
	return &product, nil
}

// UpdateProduct modifies an existing product.
func (s *InventoryService) UpdateProduct(ctx context.Context, tenantID, id string, input UpdateProductInput) (*Product, error) {
	var existing Product
	if err := s.products(tenantID).Get(ctx, id, &existing); err != nil {
		return nil, err
	}

	if input.Name != nil {
		existing.Name = *input.Name
	}
	if input.Description != nil {
		existing.Description = *input.Description
	}
	if input.Price != nil {
		existing.Price = *input.Price
	}
	if input.CostPrice != nil {
		existing.CostPrice = *input.CostPrice
	}
	if input.Category != nil {
		existing.Category = *input.Category
	}
	if input.Status != nil {
		existing.Status = *input.Status
	}
	if input.Unit != nil {
		existing.Unit = *input.Unit
	}
	existing.UpdatedAt = time.Now().UTC()

	if err := s.products(tenantID).Set(ctx, existing.ID, existing); err != nil {
		return nil, fmt.Errorf("update product: %w", err)
	}

	s.ctx.Log().Info("product updated", "id", id, "tenant", tenantID)
	return &existing, nil
}

// DeleteProduct removes a product.
func (s *InventoryService) DeleteProduct(ctx context.Context, tenantID, id string) error {
	exists, err := s.products(tenantID).Exists(ctx, id)
	if err != nil {
		return err
	}
	if !exists {
		return sdk.ErrNotFound
	}
	if err := s.products(tenantID).Delete(ctx, id); err != nil {
		return err
	}
	s.ctx.Log().Info("product deleted", "id", id, "tenant", tenantID)
	return nil
}

// AdjustStock modifies the stock quantity for a product.
func (s *InventoryService) AdjustStock(ctx context.Context, tenantID, productID string, input StockAdjustmentInput) (*Product, error) {
	var product Product
	if err := s.products(tenantID).Get(ctx, productID, &product); err != nil {
		return nil, err
	}

	newQty := product.StockQty + input.Adjustment
	if newQty < 0 {
		return nil, fmt.Errorf("stock cannot go below zero (current: %d, adjustment: %d)", product.StockQty, input.Adjustment)
	}

	product.StockQty = newQty
	product.UpdatedAt = time.Now().UTC()

	if err := s.products(tenantID).Set(ctx, product.ID, product); err != nil {
		return nil, fmt.Errorf("update stock: %w", err)
	}

	s.ctx.Log().Info("stock adjusted", "product", productID, "adjustment", input.Adjustment, "new_qty", newQty, "tenant", tenantID)
	return &product, nil
}
