package sales

import (
	"encoding/json"
	"net/http"

	"ora-erp/kernel/pkg/sdk"
)

// SalesAPI implements the HTTP handler layer for the sales module.
type SalesAPI struct {
	ctx *sdk.ModuleContext
	svc *SalesService
}

// NewSalesAPI creates a new SalesAPI.
func NewSalesAPI(ctx *sdk.ModuleContext, svc *SalesService) *SalesAPI {
	return &SalesAPI{ctx: ctx, svc: svc}
}

// ── Helpers ─────────────────────────────────────────────────────

func (a *SalesAPI) tenantID(r *http.Request) string {
	if t := r.Header.Get("X-Tenant-ID"); t != "" {
		return t
	}
	return "default"
}

func jsonOK(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "data": v})
}

func jsonErr(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "error": msg})
}

// ── Customer Handlers ───────────────────────────────────────────

func (a *SalesAPI) ListCustomers(w http.ResponseWriter, r *http.Request) {
	customers, err := a.svc.ListCustomers(r.Context(), a.tenantID(r))
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonOK(w, customers)
}

func (a *SalesAPI) CreateCustomer(w http.ResponseWriter, r *http.Request) {
	var input CreateCustomerInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid request body")
		return
	}
	c, err := a.svc.CreateCustomer(r.Context(), a.tenantID(r), input)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusCreated)
	jsonOK(w, c)
}

func (a *SalesAPI) GetCustomer(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	c, err := a.svc.GetCustomer(r.Context(), a.tenantID(r), id)
	if err != nil {
		jsonErr(w, http.StatusNotFound, err.Error())
		return
	}
	jsonOK(w, c)
}

func (a *SalesAPI) UpdateCustomer(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	c, err := a.svc.GetCustomer(r.Context(), a.tenantID(r), id)
	if err != nil {
		jsonErr(w, http.StatusNotFound, err.Error())
		return
	}
	jsonOK(w, c)
}

func (a *SalesAPI) DeleteCustomer(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := a.svc.DeleteCustomer(r.Context(), a.tenantID(r), id); err != nil {
		jsonErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonOK(w, map[string]string{"deleted": id})
}

func (a *SalesAPI) GetCustomerCredit(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	c, err := a.svc.GetCustomer(r.Context(), a.tenantID(r), id)
	if err != nil {
		jsonErr(w, http.StatusNotFound, err.Error())
		return
	}
	jsonOK(w, map[string]interface{}{
		"customer_id":      c.ID,
		"credit_limit":     c.CreditLimit,
		"credit_exposure":  c.CreditExposure,
		"credit_available": c.CreditAvailable,
		"credit_rating":    c.CreditRating,
		"credit_blocked":   c.CreditBlocked,
		"avg_days_to_pay":  c.AvgDaysToPay,
		"overdue_amount":   c.OverdueAmount,
	})
}

func (a *SalesAPI) UpdateCustomerCredit(w http.ResponseWriter, r *http.Request) {
	jsonErr(w, http.StatusNotImplemented, "credit update not yet implemented")
}

func (a *SalesAPI) GetCustomerPartners(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	c, err := a.svc.GetCustomer(r.Context(), a.tenantID(r), id)
	if err != nil {
		jsonErr(w, http.StatusNotFound, err.Error())
		return
	}
	jsonOK(w, c.Partners)
}

func (a *SalesAPI) UpdateCustomerPartners(w http.ResponseWriter, r *http.Request) {
	jsonErr(w, http.StatusNotImplemented, "partner update not yet implemented")
}

// ── Quotation Handlers ──────────────────────────────────────────

func (a *SalesAPI) ListQuotations(w http.ResponseWriter, r *http.Request) {
	quotations, err := a.svc.ListQuotations(r.Context(), a.tenantID(r))
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonOK(w, quotations)
}

func (a *SalesAPI) CreateQuotation(w http.ResponseWriter, r *http.Request) {
	jsonErr(w, http.StatusNotImplemented, "quotation creation not yet implemented")
}

func (a *SalesAPI) GetQuotation(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	q, err := a.svc.GetQuotation(r.Context(), a.tenantID(r), id)
	if err != nil {
		jsonErr(w, http.StatusNotFound, err.Error())
		return
	}
	jsonOK(w, q)
}

func (a *SalesAPI) UpdateQuotation(w http.ResponseWriter, r *http.Request) {
	jsonErr(w, http.StatusNotImplemented, "quotation update not yet implemented")
}

func (a *SalesAPI) ConvertQuotationToOrder(w http.ResponseWriter, r *http.Request) {
	jsonErr(w, http.StatusNotImplemented, "quotation conversion not yet implemented")
}

func (a *SalesAPI) RejectQuotation(w http.ResponseWriter, r *http.Request) {
	jsonErr(w, http.StatusNotImplemented, "quotation rejection not yet implemented")
}

// ── Sales Order Handlers ────────────────────────────────────────

func (a *SalesAPI) ListOrders(w http.ResponseWriter, r *http.Request) {
	orders, err := a.svc.ListOrders(r.Context(), a.tenantID(r))
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonOK(w, orders)
}

func (a *SalesAPI) CreateOrder(w http.ResponseWriter, r *http.Request) {
	var input CreateOrderInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid request body")
		return
	}
	order, err := a.svc.CreateOrder(r.Context(), a.tenantID(r), input)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusCreated)
	jsonOK(w, order)
}

func (a *SalesAPI) GetOrder(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	order, err := a.svc.GetOrder(r.Context(), a.tenantID(r), id)
	if err != nil {
		jsonErr(w, http.StatusNotFound, err.Error())
		return
	}
	jsonOK(w, order)
}

func (a *SalesAPI) UpdateOrder(w http.ResponseWriter, r *http.Request) {
	jsonErr(w, http.StatusNotImplemented, "order update not yet implemented")
}

func (a *SalesAPI) ApproveOrder(w http.ResponseWriter, r *http.Request) {
	jsonErr(w, http.StatusNotImplemented, "order approval not yet implemented")
}

func (a *SalesAPI) CancelOrder(w http.ResponseWriter, r *http.Request) {
	jsonErr(w, http.StatusNotImplemented, "order cancellation not yet implemented")
}

func (a *SalesAPI) HoldOrder(w http.ResponseWriter, r *http.Request) {
	jsonErr(w, http.StatusNotImplemented, "order hold not yet implemented")
}

func (a *SalesAPI) ReleaseOrder(w http.ResponseWriter, r *http.Request) {
	jsonErr(w, http.StatusNotImplemented, "order release not yet implemented")
}

func (a *SalesAPI) GetDocumentFlow(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	order, err := a.svc.GetOrder(r.Context(), a.tenantID(r), id)
	if err != nil {
		jsonErr(w, http.StatusNotFound, err.Error())
		return
	}
	jsonOK(w, order.DocumentFlow)
}

func (a *SalesAPI) GetOrderPricing(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	order, err := a.svc.GetOrder(r.Context(), a.tenantID(r), id)
	if err != nil {
		jsonErr(w, http.StatusNotFound, err.Error())
		return
	}
	jsonOK(w, map[string]interface{}{
		"header_conditions": order.HeaderConditions,
		"sub_total":         order.SubTotal,
		"discount_total":    order.DiscountTotal,
		"freight_total":     order.FreightTotal,
		"tax_total":         order.TaxTotal,
		"grand_total":       order.GrandTotal,
	})
}

func (a *SalesAPI) SimulateOrderPricing(w http.ResponseWriter, r *http.Request) {
	jsonErr(w, http.StatusNotImplemented, "pricing simulation not yet implemented")
}

// ── Delivery Handlers ───────────────────────────────────────────

func (a *SalesAPI) ListDeliveries(w http.ResponseWriter, r *http.Request) {
	deliveries, err := a.svc.ListDeliveries(r.Context(), a.tenantID(r))
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonOK(w, deliveries)
}

func (a *SalesAPI) CreateDelivery(w http.ResponseWriter, r *http.Request) {
	jsonErr(w, http.StatusNotImplemented, "delivery creation not yet implemented")
}

func (a *SalesAPI) GetDelivery(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	d, err := a.svc.GetDelivery(r.Context(), a.tenantID(r), id)
	if err != nil {
		jsonErr(w, http.StatusNotFound, err.Error())
		return
	}
	jsonOK(w, d)
}

func (a *SalesAPI) UpdateDelivery(w http.ResponseWriter, r *http.Request) {
	jsonErr(w, http.StatusNotImplemented, "delivery update not yet implemented")
}

func (a *SalesAPI) PickDelivery(w http.ResponseWriter, r *http.Request) {
	jsonErr(w, http.StatusNotImplemented, "pick not yet implemented")
}

func (a *SalesAPI) PackDelivery(w http.ResponseWriter, r *http.Request) {
	jsonErr(w, http.StatusNotImplemented, "pack not yet implemented")
}

func (a *SalesAPI) PostGoodsIssue(w http.ResponseWriter, r *http.Request) {
	jsonErr(w, http.StatusNotImplemented, "goods issue not yet implemented")
}

func (a *SalesAPI) ShipDelivery(w http.ResponseWriter, r *http.Request) {
	jsonErr(w, http.StatusNotImplemented, "ship not yet implemented")
}

func (a *SalesAPI) GetShipmentTracking(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	d, err := a.svc.GetDelivery(r.Context(), a.tenantID(r), id)
	if err != nil {
		jsonErr(w, http.StatusNotFound, err.Error())
		return
	}
	jsonOK(w, map[string]interface{}{
		"tracking_number":   d.TrackingNumber,
		"tracking_url":      d.TrackingURL,
		"carrier":           d.CarrierName,
		"status":            d.TransportationStatus,
		"estimated_arrival": d.EstimatedArrival,
		"bill_of_lading":    d.BillOfLading,
	})
}

// ── Invoice Handlers ────────────────────────────────────────────

func (a *SalesAPI) ListInvoices(w http.ResponseWriter, r *http.Request) {
	invoices, err := a.svc.ListInvoices(r.Context(), a.tenantID(r))
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonOK(w, invoices)
}

func (a *SalesAPI) CreateInvoice(w http.ResponseWriter, r *http.Request) {
	jsonErr(w, http.StatusNotImplemented, "invoice creation not yet implemented")
}

func (a *SalesAPI) GetInvoice(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	inv, err := a.svc.GetInvoice(r.Context(), a.tenantID(r), id)
	if err != nil {
		jsonErr(w, http.StatusNotFound, err.Error())
		return
	}
	jsonOK(w, inv)
}

func (a *SalesAPI) ReleaseInvoice(w http.ResponseWriter, r *http.Request) {
	jsonErr(w, http.StatusNotImplemented, "invoice release not yet implemented")
}

func (a *SalesAPI) CancelInvoice(w http.ResponseWriter, r *http.Request) {
	jsonErr(w, http.StatusNotImplemented, "invoice cancellation not yet implemented")
}

func (a *SalesAPI) SendInvoice(w http.ResponseWriter, r *http.Request) {
	jsonErr(w, http.StatusNotImplemented, "invoice send not yet implemented")
}

// ── Return Handlers ─────────────────────────────────────────────

func (a *SalesAPI) ListReturns(w http.ResponseWriter, r *http.Request) {
	returns, err := a.svc.ListReturns(r.Context(), a.tenantID(r))
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonOK(w, returns)
}

func (a *SalesAPI) CreateReturn(w http.ResponseWriter, r *http.Request) {
	jsonErr(w, http.StatusNotImplemented, "return creation not yet implemented")
}

func (a *SalesAPI) GetReturn(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	ret, err := a.svc.GetReturn(r.Context(), a.tenantID(r), id)
	if err != nil {
		jsonErr(w, http.StatusNotFound, err.Error())
		return
	}
	jsonOK(w, ret)
}

func (a *SalesAPI) UpdateReturn(w http.ResponseWriter, r *http.Request) {
	jsonErr(w, http.StatusNotImplemented, "return update not yet implemented")
}

func (a *SalesAPI) ApproveReturn(w http.ResponseWriter, r *http.Request) {
	jsonErr(w, http.StatusNotImplemented, "return approval not yet implemented")
}

func (a *SalesAPI) ReceiveReturn(w http.ResponseWriter, r *http.Request) {
	jsonErr(w, http.StatusNotImplemented, "return receive not yet implemented")
}

func (a *SalesAPI) CreateCreditMemo(w http.ResponseWriter, r *http.Request) {
	jsonErr(w, http.StatusNotImplemented, "credit memo not yet implemented")
}

// ── Pricing Handlers ────────────────────────────────────────────

func (a *SalesAPI) ListPricingConditions(w http.ResponseWriter, r *http.Request) {
	conditions, err := a.svc.ListPricingConditions(r.Context(), a.tenantID(r))
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonOK(w, conditions)
}

func (a *SalesAPI) CreatePricingCondition(w http.ResponseWriter, r *http.Request) {
	var p PricingConditionRecord
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := a.svc.CreatePricingCondition(r.Context(), a.tenantID(r), &p); err != nil {
		jsonErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusCreated)
	jsonOK(w, p)
}

func (a *SalesAPI) GetPricingCondition(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	p, err := a.svc.GetPricingCondition(r.Context(), a.tenantID(r), id)
	if err != nil {
		jsonErr(w, http.StatusNotFound, err.Error())
		return
	}
	jsonOK(w, p)
}

func (a *SalesAPI) UpdatePricingCondition(w http.ResponseWriter, r *http.Request) {
	jsonErr(w, http.StatusNotImplemented, "pricing update not yet implemented")
}

func (a *SalesAPI) DeletePricingCondition(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := a.svc.DeletePricingCondition(r.Context(), a.tenantID(r), id); err != nil {
		jsonErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonOK(w, map[string]string{"deleted": id})
}

func (a *SalesAPI) SimulatePricing(w http.ResponseWriter, r *http.Request) {
	jsonErr(w, http.StatusNotImplemented, "pricing simulation not yet implemented")
}

// ── Analytics Handlers ──────────────────────────────────────────

func (a *SalesAPI) SalesPipeline(w http.ResponseWriter, r *http.Request) {
	jsonErr(w, http.StatusNotImplemented, "pipeline analytics not yet implemented")
}

func (a *SalesAPI) RevenueAnalytics(w http.ResponseWriter, r *http.Request) {
	jsonErr(w, http.StatusNotImplemented, "revenue analytics not yet implemented")
}

func (a *SalesAPI) TopCustomers(w http.ResponseWriter, r *http.Request) {
	jsonErr(w, http.StatusNotImplemented, "top customers not yet implemented")
}

func (a *SalesAPI) TopProducts(w http.ResponseWriter, r *http.Request) {
	jsonErr(w, http.StatusNotImplemented, "top products not yet implemented")
}

func (a *SalesAPI) ConversionRate(w http.ResponseWriter, r *http.Request) {
	jsonErr(w, http.StatusNotImplemented, "conversion rate not yet implemented")
}

func (a *SalesAPI) DashboardStats(w http.ResponseWriter, r *http.Request) {
	stats, err := a.svc.DashboardStats(r.Context(), a.tenantID(r))
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonOK(w, stats)
}
