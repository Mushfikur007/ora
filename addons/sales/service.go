package sales

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"ora-erp/kernel/pkg/sdk"
)

// SalesService contains the business logic for the sales module.
type SalesService struct {
	ctx *sdk.ModuleContext
}

// NewSalesService creates a new SalesService.
func NewSalesService(ctx *sdk.ModuleContext) *SalesService {
	return &SalesService{ctx: ctx}
}

// ── Customer CRUD ───────────────────────────────────────────────

func (s *SalesService) ListCustomers(ctx context.Context, tenantID string) ([]Customer, error) {
	coll := s.ctx.Store().ForTenant(tenantID).Collection("customers")
	items, err := coll.GetAll(ctx, func() interface{} { return &Customer{} })
	if err != nil {
		return nil, err
	}
	out := make([]Customer, 0, len(items))
	for _, item := range items {
		if c, ok := item.(*Customer); ok {
			out = append(out, *c)
		}
	}
	return out, nil
}

func (s *SalesService) GetCustomer(ctx context.Context, tenantID, id string) (*Customer, error) {
	coll := s.ctx.Store().ForTenant(tenantID).Collection("customers")
	var c Customer
	if err := coll.Get(ctx, id, &c); err != nil {
		return nil, fmt.Errorf("customer %s not found", id)
	}
	return &c, nil
}

func (s *SalesService) CreateCustomer(ctx context.Context, tenantID string, input CreateCustomerInput) (*Customer, error) {
	c := &Customer{
		ID:                  uuid.New().String(),
		AccountGroup:        input.AccountGroup,
		CustomerType:        input.CustomerType,
		Status:              "active",
		Name1:               input.Name1,
		Name2:               input.Name2,
		LegalName:           input.LegalName,
		IndustryCode:        input.IndustryCode,
		Phone:               input.Phone,
		Email:               input.Email,
		MainAddress:         input.MainAddress,
		Currency:            input.Currency,
		PaymentTermsCode:    input.PaymentTermsCode,
		SalesOrg:            input.SalesOrg,
		DistributionChannel: input.DistributionChannel,
		Division:            input.Division,
		TaxNumber1:          input.TaxNumber1,
		CreditLimit:         input.CreditLimit,
		CreditAvailable:     input.CreditLimit,
		ABCClassification:   "C",
		CustomFields:        input.CustomFields,
		TenantID:            tenantID,
		CreatedAt:           time.Now(),
		UpdatedAt:           time.Now(),
	}

	coll := s.ctx.Store().ForTenant(tenantID).Collection("customers")
	if err := coll.Set(ctx, c.ID, c); err != nil {
		return nil, err
	}

	s.ctx.Events().Publish(ctx, "sales.customer.created", map[string]interface{}{
		"customer_id": c.ID,
		"name":        c.Name1,
		"tenant_id":   tenantID,
	})
	return c, nil
}

func (s *SalesService) DeleteCustomer(ctx context.Context, tenantID, id string) error {
	coll := s.ctx.Store().ForTenant(tenantID).Collection("customers")
	if err := coll.Delete(ctx, id); err != nil {
		return err
	}
	s.ctx.Events().Publish(ctx, "sales.customer.deleted", map[string]interface{}{
		"customer_id": id,
		"tenant_id":   tenantID,
	})
	return nil
}

// ── Sales Order CRUD ────────────────────────────────────────────

func (s *SalesService) ListOrders(ctx context.Context, tenantID string) ([]SalesOrder, error) {
	coll := s.ctx.Store().ForTenant(tenantID).Collection("sales_orders")
	items, err := coll.GetAll(ctx, func() interface{} { return &SalesOrder{} })
	if err != nil {
		return nil, err
	}
	out := make([]SalesOrder, 0, len(items))
	for _, item := range items {
		if o, ok := item.(*SalesOrder); ok {
			out = append(out, *o)
		}
	}
	return out, nil
}

func (s *SalesService) GetOrder(ctx context.Context, tenantID, id string) (*SalesOrder, error) {
	coll := s.ctx.Store().ForTenant(tenantID).Collection("sales_orders")
	var o SalesOrder
	if err := coll.Get(ctx, id, &o); err != nil {
		return nil, fmt.Errorf("order %s not found", id)
	}
	return &o, nil
}

func (s *SalesService) CreateOrder(ctx context.Context, tenantID string, input CreateOrderInput) (*SalesOrder, error) {
	now := time.Now()
	order := &SalesOrder{
		ID:                    uuid.New().String(),
		OrderNumber:           fmt.Sprintf("SO-%s", uuid.New().String()[:8]),
		OrderType:             input.OrderType,
		Status:                "confirmed",
		OverallDeliveryStatus: "not_yet",
		OverallBillingStatus:  "not_yet",
		OverallBlockStatus:    "none",
		SoldToPartyID:         input.SoldToPartyID,
		ShipToPartyID:         input.ShipToPartyID,
		OrderDate:             now,
		RequestedDeliveryDate: input.RequestedDeliveryDate,
		PricingDate:           now,
		Currency:              input.Currency,
		PaymentTermsCode:      input.PaymentTermsCode,
		IncotermsCode:         input.IncotermsCode,
		IncotermsLocation1:    input.IncotermsLocation1,
		CustomerPO:            input.CustomerPO,
		HeaderText:            input.HeaderText,
		CustomFields:          input.CustomFields,
		TenantID:              tenantID,
		CreatedAt:             now,
		UpdatedAt:             now,
	}

	// Build items from input.
	var subTotal float64
	for i, it := range input.Items {
		item := SalesOrderItem{
			ItemNumber:         (i + 1) * 10,
			ItemCategory:       "TAN",
			Status:             "open",
			DeliveryStatus:     "not_yet",
			BillingStatus:      "not_yet",
			ProductID:          it.ProductID,
			OrderQuantity:      it.Quantity,
			OpenQuantity:       it.Quantity,
			UnitOfMeasure:      it.UnitOfMeasure,
			ItemText:           it.ItemText,
			CustomerMaterialNum: it.CustomerMaterialNum,
		}
		subTotal += item.NetValue
		order.Items = append(order.Items, item)
	}
	order.SubTotal = subTotal
	order.GrandTotal = subTotal

	coll := s.ctx.Store().ForTenant(tenantID).Collection("sales_orders")
	if err := coll.Set(ctx, order.ID, order); err != nil {
		return nil, err
	}

	s.ctx.Events().Publish(ctx, "sales.order.created", map[string]interface{}{
		"order_id":     order.ID,
		"order_number": order.OrderNumber,
		"customer_id":  order.SoldToPartyID,
		"total":        order.GrandTotal,
		"tenant_id":    tenantID,
	})
	return order, nil
}

func (s *SalesService) DeleteOrder(ctx context.Context, tenantID, id string) error {
	coll := s.ctx.Store().ForTenant(tenantID).Collection("sales_orders")
	return coll.Delete(ctx, id)
}

// ── Quotation CRUD ──────────────────────────────────────────────

func (s *SalesService) ListQuotations(ctx context.Context, tenantID string) ([]Quotation, error) {
	coll := s.ctx.Store().ForTenant(tenantID).Collection("quotations")
	items, err := coll.GetAll(ctx, func() interface{} { return &Quotation{} })
	if err != nil {
		return nil, err
	}
	out := make([]Quotation, 0, len(items))
	for _, item := range items {
		if q, ok := item.(*Quotation); ok {
			out = append(out, *q)
		}
	}
	return out, nil
}

func (s *SalesService) GetQuotation(ctx context.Context, tenantID, id string) (*Quotation, error) {
	coll := s.ctx.Store().ForTenant(tenantID).Collection("quotations")
	var q Quotation
	if err := coll.Get(ctx, id, &q); err != nil {
		return nil, fmt.Errorf("quotation %s not found", id)
	}
	return &q, nil
}

// ── Delivery CRUD ───────────────────────────────────────────────

func (s *SalesService) ListDeliveries(ctx context.Context, tenantID string) ([]Delivery, error) {
	coll := s.ctx.Store().ForTenant(tenantID).Collection("deliveries")
	items, err := coll.GetAll(ctx, func() interface{} { return &Delivery{} })
	if err != nil {
		return nil, err
	}
	out := make([]Delivery, 0, len(items))
	for _, item := range items {
		if d, ok := item.(*Delivery); ok {
			out = append(out, *d)
		}
	}
	return out, nil
}

func (s *SalesService) GetDelivery(ctx context.Context, tenantID, id string) (*Delivery, error) {
	coll := s.ctx.Store().ForTenant(tenantID).Collection("deliveries")
	var d Delivery
	if err := coll.Get(ctx, id, &d); err != nil {
		return nil, fmt.Errorf("delivery %s not found", id)
	}
	return &d, nil
}

// ── Invoice CRUD ────────────────────────────────────────────────

func (s *SalesService) ListInvoices(ctx context.Context, tenantID string) ([]Invoice, error) {
	coll := s.ctx.Store().ForTenant(tenantID).Collection("invoices")
	items, err := coll.GetAll(ctx, func() interface{} { return &Invoice{} })
	if err != nil {
		return nil, err
	}
	out := make([]Invoice, 0, len(items))
	for _, item := range items {
		if inv, ok := item.(*Invoice); ok {
			out = append(out, *inv)
		}
	}
	return out, nil
}

func (s *SalesService) GetInvoice(ctx context.Context, tenantID, id string) (*Invoice, error) {
	coll := s.ctx.Store().ForTenant(tenantID).Collection("invoices")
	var inv Invoice
	if err := coll.Get(ctx, id, &inv); err != nil {
		return nil, fmt.Errorf("invoice %s not found", id)
	}
	return &inv, nil
}

// ── Return CRUD ─────────────────────────────────────────────────

func (s *SalesService) ListReturns(ctx context.Context, tenantID string) ([]ReturnOrder, error) {
	coll := s.ctx.Store().ForTenant(tenantID).Collection("returns")
	items, err := coll.GetAll(ctx, func() interface{} { return &ReturnOrder{} })
	if err != nil {
		return nil, err
	}
	out := make([]ReturnOrder, 0, len(items))
	for _, item := range items {
		if r, ok := item.(*ReturnOrder); ok {
			out = append(out, *r)
		}
	}
	return out, nil
}

func (s *SalesService) GetReturn(ctx context.Context, tenantID, id string) (*ReturnOrder, error) {
	coll := s.ctx.Store().ForTenant(tenantID).Collection("returns")
	var r ReturnOrder
	if err := coll.Get(ctx, id, &r); err != nil {
		return nil, fmt.Errorf("return %s not found", id)
	}
	return &r, nil
}

// ── Pricing Conditions ──────────────────────────────────────────

func (s *SalesService) ListPricingConditions(ctx context.Context, tenantID string) ([]PricingConditionRecord, error) {
	coll := s.ctx.Store().ForTenant(tenantID).Collection("pricing_conditions")
	items, err := coll.GetAll(ctx, func() interface{} { return &PricingConditionRecord{} })
	if err != nil {
		return nil, err
	}
	out := make([]PricingConditionRecord, 0, len(items))
	for _, item := range items {
		if p, ok := item.(*PricingConditionRecord); ok {
			out = append(out, *p)
		}
	}
	return out, nil
}

func (s *SalesService) GetPricingCondition(ctx context.Context, tenantID, id string) (*PricingConditionRecord, error) {
	coll := s.ctx.Store().ForTenant(tenantID).Collection("pricing_conditions")
	var p PricingConditionRecord
	if err := coll.Get(ctx, id, &p); err != nil {
		return nil, fmt.Errorf("pricing condition %s not found", id)
	}
	return &p, nil
}

func (s *SalesService) CreatePricingCondition(ctx context.Context, tenantID string, p *PricingConditionRecord) error {
	p.ID = uuid.New().String()
	p.TenantID = tenantID
	p.CreatedAt = time.Now()
	coll := s.ctx.Store().ForTenant(tenantID).Collection("pricing_conditions")
	return coll.Set(ctx, p.ID, p)
}

func (s *SalesService) DeletePricingCondition(ctx context.Context, tenantID, id string) error {
	coll := s.ctx.Store().ForTenant(tenantID).Collection("pricing_conditions")
	return coll.Delete(ctx, id)
}

// ── Dashboard ───────────────────────────────────────────────────

func (s *SalesService) DashboardStats(ctx context.Context, tenantID string) (*DashboardStatsResponse, error) {
	customers, _ := s.ListCustomers(ctx, tenantID)
	orders, _ := s.ListOrders(ctx, tenantID)
	quotations, _ := s.ListQuotations(ctx, tenantID)
	invoices, _ := s.ListInvoices(ctx, tenantID)
	returns, _ := s.ListReturns(ctx, tenantID)

	stats := &DashboardStatsResponse{
		TotalCustomers: len(customers),
		OrdersByStatus: make(map[string]int),
	}

	for _, c := range customers {
		if c.Status == "active" {
			stats.ActiveCustomers++
		}
	}
	for _, q := range quotations {
		if q.Status == "sent" || q.Status == "draft" {
			stats.OpenQuotations++
			stats.QuotationValue += q.GrandTotal
		}
	}
	for _, o := range orders {
		stats.OrdersByStatus[o.Status]++
		if o.Status != "completed" && o.Status != "cancelled" {
			stats.OpenOrders++
			stats.OrderValue += o.GrandTotal
		}
	}
	for _, inv := range invoices {
		if inv.PaymentStatus != "paid" {
			stats.OpenInvoices++
			if inv.Status == "overdue" {
				stats.OverdueInvoices++
				stats.OverdueAmount += inv.BalanceDue
			}
		}
	}
	for _, r := range returns {
		if r.Status != "closed" && r.Status != "rejected" {
			stats.OpenReturns++
		}
	}

	if len(orders) > 0 {
		var total float64
		for _, o := range orders {
			total += o.GrandTotal
		}
		stats.AvgOrderValue = total / float64(len(orders))
	}

	return stats, nil
}
