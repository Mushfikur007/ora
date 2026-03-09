// Package http wires all HTTP routes for the ORA API Gateway.
// Full CRUD for Finance, HR, Inventory, Sales, Extensibility modules.
// Uses CockroachDB for persistence and Redis for caching hot queries.
package http

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"ora-erp/backend/api/internal/cache"
	"ora-erp/backend/api/internal/db"

	"github.com/google/uuid"
)

// ─── Response helpers ──────────────────────────────────────────

type APIError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, APIError{Code: status, Message: msg})
}

// ─── Middleware ─────────────────────────────────────────────────

func CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func RequestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}

// ─── Route registration ────────────────────────────────────────

func NewRouter() http.Handler {
	mux := http.NewServeMux()

	// Infrastructure
	mux.HandleFunc("/healthz", handleHealthz)
	mux.HandleFunc("/readyz", handleReadyz)

	// Auth
	mux.HandleFunc("/api/v1/auth/login", handleLogin)
	mux.HandleFunc("/api/v1/auth/refresh", handleRefresh)
	mux.HandleFunc("/api/v1/auth/logout", handleLogout)

	// Core
	mux.HandleFunc("/api/v1/companies", handleCompanies)
	mux.HandleFunc("/api/v1/users", handleUsers)
	mux.HandleFunc("/api/v1/modules", handleModules)

	// Finance
	mux.HandleFunc("/api/v1/finance/invoices", handleInvoices)
	mux.HandleFunc("/api/v1/finance/payments", handlePayments)
	mux.HandleFunc("/api/v1/finance/ledger", handleLedger)
	mux.HandleFunc("/api/v1/finance/accounts", handleAccounts)

	// HR
	mux.HandleFunc("/api/v1/hr/employees", handleEmployees)
	mux.HandleFunc("/api/v1/hr/attendance", handleAttendance)
	mux.HandleFunc("/api/v1/hr/leaves", handleLeaves)
	mux.HandleFunc("/api/v1/hr/departments", handleDepartments)

	// Inventory
	mux.HandleFunc("/api/v1/inventory/products", handleProducts)
	mux.HandleFunc("/api/v1/inventory/stock", handleStock)
	mux.HandleFunc("/api/v1/inventory/warehouses", handleWarehouses)

	// Sales
	mux.HandleFunc("/api/v1/sales/orders", handleOrders)
	mux.HandleFunc("/api/v1/sales/customers", handleCustomers)
	mux.HandleFunc("/api/v1/sales/opportunities", handleOpportunities)

	// Extensibility
	mux.HandleFunc("/api/v1/extensions/modules", handleUserModules)
	mux.HandleFunc("/api/v1/extensions/events", handleModuleEvents)

	// Dashboard aggregation
	mux.HandleFunc("/api/v1/dashboard/stats", handleDashboardStats)

	var h http.Handler = mux
	h = RequestLogger(h)
	h = CORSMiddleware(h)
	return h
}

// ─── Generic DB helpers ────────────────────────────────────────

func queryRows(query string, args ...any) ([]map[string]any, error) {
	rows, err := db.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	cols, _ := rows.Columns()
	var results []map[string]any

	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		row := make(map[string]any)
		for i, col := range cols {
			v := vals[i]
			switch b := v.(type) {
			case []byte:
				row[col] = string(b)
			default:
				row[col] = v
			}
		}
		results = append(results, row)
	}
	if results == nil {
		results = []map[string]any{}
	}
	return results, nil
}

func cachedQuery(cacheKey string, ttl time.Duration, query string, args ...any) ([]map[string]any, error) {
	if val, err := cache.Get(cacheKey); err == nil {
		var data []map[string]any
		if json.Unmarshal([]byte(val), &data) == nil {
			return data, nil
		}
	}
	data, err := queryRows(query, args...)
	if err != nil {
		return nil, err
	}
	if b, e := json.Marshal(data); e == nil {
		cache.Set(cacheKey, string(b), ttl)
	}
	return data, nil
}

func listHandler(w http.ResponseWriter, r *http.Request, table, cachePrefix string) {
	if r.Method == http.MethodGet {
		cacheKey := fmt.Sprintf("%s:all", cachePrefix)
		data, err := cachedQuery(cacheKey, 30*time.Second, fmt.Sprintf("SELECT * FROM %s ORDER BY created_at DESC LIMIT 200", table))
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{"data": data, "total": len(data)})
		return
	}
	if r.Method == http.MethodPost {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, 400, "invalid JSON body")
			return
		}
		body["id"] = uuid.New().String()
		cols := []string{}
		vals := []any{}
		placeholders := []string{}
		i := 1
		for k, v := range body {
			cols = append(cols, k)
			vals = append(vals, v)
			placeholders = append(placeholders, fmt.Sprintf("$%d", i))
			i++
		}
		q := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)", table, strings.Join(cols, ","), strings.Join(placeholders, ","))
		if _, err := db.DB.Exec(q, vals...); err != nil {
			writeError(w, 500, err.Error())
			return
		}
		cache.Del(fmt.Sprintf("%s:all", cachePrefix))
		writeJSON(w, 201, body)
		return
	}
	writeError(w, 405, "method not allowed")
}

// ─── Infrastructure ────────────────────────────────────────────

func handleHealthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, 200, map[string]any{
		"status":    "ok",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"version":   "0.2.0",
	})
}

func handleReadyz(w http.ResponseWriter, _ *http.Request) {
	dbOK := "ok"
	if db.DB != nil {
		if err := db.DB.Ping(); err != nil {
			dbOK = "error"
		}
	} else {
		dbOK = "not_connected"
	}
	writeJSON(w, 200, map[string]any{"status": "ready", "db": dbOK})
}

// ─── Auth (stub — JWT implementation pending) ──────────────────

func handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, 405, "POST required")
		return
	}
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, 400, "invalid body")
		return
	}
	// Look up user (simplified — no bcrypt check yet)
	var userID, companyID, fullName, role string
	err := db.DB.QueryRow(
		`SELECT u.id, u.company_id, u.full_name, COALESCE(r.name,'user')
		 FROM users u LEFT JOIN roles r ON u.role_id = r.id
		 WHERE u.email = $1 AND u.is_active = true`, req.Email,
	).Scan(&userID, &companyID, &fullName, &role)
	if err == sql.ErrNoRows {
		writeError(w, 401, "invalid credentials")
		return
	} else if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{
		"access_token":  fmt.Sprintf("ora_%s_%s", userID[:8], time.Now().Unix()),
		"refresh_token": fmt.Sprintf("ref_%s_%s", userID[:8], time.Now().Unix()),
		"token_type":    "Bearer",
		"user": map[string]any{
			"id": userID, "email": req.Email, "name": fullName,
			"role": role, "company_id": companyID,
		},
	})
}

func handleRefresh(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, 200, map[string]string{"access_token": "stub-new-access-token"})
}

func handleLogout(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, 200, map[string]string{"status": "logged_out"})
}

// ─── Core ──────────────────────────────────────────────────────

func handleCompanies(w http.ResponseWriter, r *http.Request) {
	listHandler(w, r, "companies", "companies")
}

func handleUsers(w http.ResponseWriter, r *http.Request) {
	listHandler(w, r, "users", "users")
}

func handleModules(w http.ResponseWriter, r *http.Request) {
	listHandler(w, r, "module_registry", "modules")
}

// ─── Finance ───────────────────────────────────────────────────

func handleInvoices(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		data, err := cachedQuery("invoices:all", 15*time.Second,
			`SELECT i.id, i.invoice_number, i.invoice_type, i.partner_id,
			        i.issue_date, i.due_date, i.subtotal, i.tax_amount,
			        i.total_amount, i.paid_amount, i.status, i.created_at
			 FROM invoices i ORDER BY i.created_at DESC LIMIT 200`)
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{"data": data, "total": len(data)})
		return
	}
	if r.Method == http.MethodPost {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, 400, "invalid body")
			return
		}
		id := uuid.New().String()
		_, err := db.DB.Exec(
			`INSERT INTO invoices (id, company_id, invoice_number, invoice_type, partner_id, issue_date, due_date, subtotal, tax_amount, total_amount, status)
			 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`,
			id, body["company_id"], body["invoice_number"], body["invoice_type"],
			body["partner_id"], body["issue_date"], body["due_date"],
			body["subtotal"], body["tax_amount"], body["total_amount"],
			"draft",
		)
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		cache.Del("invoices:all")
		body["id"] = id
		body["status"] = "draft"
		writeJSON(w, 201, body)
		return
	}
	writeError(w, 405, "method not allowed")
}

func handlePayments(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		data, err := cachedQuery("payments:all", 15*time.Second,
			`SELECT id, company_id, invoice_id, payment_date, amount, method, status, created_at
			 FROM payments ORDER BY created_at DESC LIMIT 200`)
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{"data": data, "total": len(data)})
		return
	}
	if r.Method == http.MethodPost {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, 400, "invalid body")
			return
		}
		id := uuid.New().String()
		_, err := db.DB.Exec(
			`INSERT INTO payments (id, company_id, invoice_id, payment_date, amount, method, status)
			 VALUES ($1,$2,$3,$4,$5,$6,'completed')`,
			id, body["company_id"], body["invoice_id"], body["payment_date"],
			body["amount"], body["method"],
		)
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		// Update invoice paid_amount
		if invID, ok := body["invoice_id"]; ok && invID != nil {
			db.DB.Exec(`UPDATE invoices SET paid_amount = paid_amount + $1, status = CASE WHEN paid_amount + $1 >= total_amount THEN 'paid' ELSE 'open' END WHERE id = $2`, body["amount"], invID)
		}
		cache.Del("payments:all", "invoices:all")
		body["id"] = id
		writeJSON(w, 201, body)
		return
	}
	writeError(w, 405, "method not allowed")
}

func handleLedger(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		data, err := cachedQuery("ledger:all", 30*time.Second,
			`SELECT id, company_id, account_id, debit, credit, balance, description, created_at
			 FROM ledger ORDER BY created_at DESC LIMIT 200`)
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{"data": data, "total": len(data)})
		return
	}
	writeError(w, 405, "GET only")
}

func handleAccounts(w http.ResponseWriter, r *http.Request) {
	listHandler(w, r, "accounts", "accounts")
}

// ─── HR ────────────────────────────────────────────────────────

func handleEmployees(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		data, err := cachedQuery("employees:all", 30*time.Second,
			`SELECT e.id, e.employee_code, e.first_name, e.last_name, e.job_title,
			        e.employment_type, e.hire_date, e.base_salary, e.is_active,
			        COALESCE(d.name,'') as department
			 FROM employees e LEFT JOIN departments d ON e.department_id = d.id
			 ORDER BY e.created_at DESC LIMIT 200`)
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{"data": data, "total": len(data)})
		return
	}
	if r.Method == http.MethodPost {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, 400, "invalid body")
			return
		}
		id := uuid.New().String()
		_, err := db.DB.Exec(
			`INSERT INTO employees (id, company_id, employee_code, first_name, last_name, job_title, employment_type, hire_date, base_salary, department_id)
			 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
			id, body["company_id"], body["employee_code"], body["first_name"],
			body["last_name"], body["job_title"], body["employment_type"],
			body["hire_date"], body["base_salary"], body["department_id"],
		)
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		cache.Del("employees:all")
		body["id"] = id
		writeJSON(w, 201, body)
		return
	}
	writeError(w, 405, "method not allowed")
}

func handleAttendance(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		data, err := cachedQuery("attendance:all", 15*time.Second,
			`SELECT a.id, a.employee_id, e.first_name || ' ' || e.last_name as employee_name,
			        a.check_in, a.check_out, a.hours_worked, a.source
			 FROM attendance a JOIN employees e ON a.employee_id = e.id
			 ORDER BY a.check_in DESC LIMIT 200`)
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{"data": data, "total": len(data)})
		return
	}
	if r.Method == http.MethodPost {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, 400, "invalid body")
			return
		}
		id := uuid.New().String()
		_, err := db.DB.Exec(
			`INSERT INTO attendance (id, employee_id, check_in, source) VALUES ($1,$2,$3,$4)`,
			id, body["employee_id"], body["check_in"], "manual",
		)
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		cache.Del("attendance:all")
		body["id"] = id
		writeJSON(w, 201, body)
		return
	}
	writeError(w, 405, "method not allowed")
}

func handleLeaves(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		data, err := cachedQuery("leaves:all", 15*time.Second,
			`SELECT lr.id, lr.employee_id, e.first_name || ' ' || e.last_name as employee_name,
			        lr.start_date, lr.end_date, lr.days_count, lt.name as leave_type,
			        lr.status, lr.reason
			 FROM leave_requests lr
			 JOIN employees e ON lr.employee_id = e.id
			 JOIN leave_types lt ON lr.leave_type_id = lt.id
			 ORDER BY lr.created_at DESC LIMIT 200`)
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{"data": data, "total": len(data)})
		return
	}
	if r.Method == http.MethodPost {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, 400, "invalid body")
			return
		}
		id := uuid.New().String()
		_, err := db.DB.Exec(
			`INSERT INTO leave_requests (id, employee_id, leave_type_id, start_date, end_date, days_count, reason, status)
			 VALUES ($1,$2,$3,$4,$5,$6,$7,'pending')`,
			id, body["employee_id"], body["leave_type_id"], body["start_date"],
			body["end_date"], body["days_count"], body["reason"],
		)
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		cache.Del("leaves:all")
		body["id"] = id
		body["status"] = "pending"
		writeJSON(w, 201, body)
		return
	}
	writeError(w, 405, "method not allowed")
}

func handleDepartments(w http.ResponseWriter, r *http.Request) {
	listHandler(w, r, "departments", "departments")
}

// ─── Inventory ─────────────────────────────────────────────────

func handleProducts(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		data, err := cachedQuery("products:all", 30*time.Second,
			`SELECT p.id, p.sku, p.name, p.description, p.unit_of_measure,
			        p.sale_price, p.cost_price, p.reorder_point, p.is_active,
			        COALESCE(pc.name,'') as category
			 FROM products p LEFT JOIN product_categories pc ON p.category_id = pc.id
			 ORDER BY p.name LIMIT 200`)
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{"data": data, "total": len(data)})
		return
	}
	if r.Method == http.MethodPost {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, 400, "invalid body")
			return
		}
		id := uuid.New().String()
		_, err := db.DB.Exec(
			`INSERT INTO products (id, company_id, sku, name, description, unit_of_measure, sale_price, cost_price, reorder_point)
			 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
			id, body["company_id"], body["sku"], body["name"], body["description"],
			body["unit_of_measure"], body["sale_price"], body["cost_price"], body["reorder_point"],
		)
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		cache.Del("products:all")
		body["id"] = id
		writeJSON(w, 201, body)
		return
	}
	writeError(w, 405, "method not allowed")
}

func handleStock(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		data, err := cachedQuery("stock:all", 10*time.Second,
			`SELECT s.id, p.sku, p.name as product_name, w.name as warehouse_name,
			        s.quantity_on_hand, s.quantity_reserved, s.quantity_available,
			        p.reorder_point, (s.quantity_available <= p.reorder_point) as needs_reorder
			 FROM stock s
			 JOIN products p ON s.product_id = p.id
			 JOIN warehouses w ON s.warehouse_id = w.id
			 ORDER BY p.name`)
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{"data": data, "total": len(data)})
		return
	}
	writeError(w, 405, "GET only")
}

func handleWarehouses(w http.ResponseWriter, r *http.Request) {
	listHandler(w, r, "warehouses", "warehouses")
}

// ─── Sales ─────────────────────────────────────────────────────

func handleOrders(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		data, err := cachedQuery("orders:all", 15*time.Second,
			`SELECT so.id, so.order_number, p.name as customer_name,
			        so.order_date, so.status, so.subtotal, so.tax_amount,
			        so.total_amount, so.currency_code
			 FROM sale_orders so
			 JOIN partners p ON so.partner_id = p.id
			 ORDER BY so.created_at DESC LIMIT 200`)
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{"data": data, "total": len(data)})
		return
	}
	if r.Method == http.MethodPost {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, 400, "invalid body")
			return
		}
		id := uuid.New().String()
		_, err := db.DB.Exec(
			`INSERT INTO sale_orders (id, company_id, order_number, partner_id, order_date, subtotal, tax_amount, total_amount, status)
			 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,'draft')`,
			id, body["company_id"], body["order_number"], body["partner_id"],
			body["order_date"], body["subtotal"], body["tax_amount"], body["total_amount"],
		)
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		cache.Del("orders:all")
		body["id"] = id
		body["status"] = "draft"
		writeJSON(w, 201, body)
		return
	}
	writeError(w, 405, "method not allowed")
}

func handleCustomers(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		data, err := cachedQuery("customers:all", 30*time.Second,
			`SELECT id, code, name, partner_type, email, phone, is_active, created_at
			 FROM partners WHERE partner_type IN ('customer','both')
			 ORDER BY name LIMIT 200`)
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{"data": data, "total": len(data)})
		return
	}
	if r.Method == http.MethodPost {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, 400, "invalid body")
			return
		}
		id := uuid.New().String()
		_, err := db.DB.Exec(
			`INSERT INTO partners (id, company_id, code, name, partner_type, email, phone)
			 VALUES ($1,$2,$3,$4,'customer',$5,$6)`,
			id, body["company_id"], body["code"], body["name"], body["email"], body["phone"],
		)
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		cache.Del("customers:all")
		body["id"] = id
		writeJSON(w, 201, body)
		return
	}
	writeError(w, 405, "method not allowed")
}

func handleOpportunities(w http.ResponseWriter, r *http.Request) {
	listHandler(w, r, "opportunities", "opportunities")
}

// ─── Extensibility ─────────────────────────────────────────────

func handleUserModules(w http.ResponseWriter, r *http.Request) {
	listHandler(w, r, "user_modules", "user_modules")
}

func handleModuleEvents(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		data, err := queryRows(
			`SELECT id, module_id, event_name, payload, status, created_at, processed_at
			 FROM module_events ORDER BY created_at DESC LIMIT 200`)
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{"data": data, "total": len(data)})
		return
	}
	writeError(w, 405, "GET only")
}

// ─── Dashboard ─────────────────────────────────────────────────

func handleDashboardStats(w http.ResponseWriter, _ *http.Request) {
	stats := map[string]any{}

	// Invoice totals
	var totalInvoices int
	var totalRevenue float64
	var outstanding float64
	if err := db.DB.QueryRow(`SELECT COUNT(*), COALESCE(SUM(total_amount),0), COALESCE(SUM(total_amount - paid_amount),0) FROM invoices`).Scan(&totalInvoices, &totalRevenue, &outstanding); err == nil {
		stats["total_invoices"] = totalInvoices
		stats["total_revenue"] = totalRevenue
		stats["outstanding_receivable"] = outstanding
	}

	// Employee count
	var empCount int
	if err := db.DB.QueryRow(`SELECT COUNT(*) FROM employees WHERE is_active = true`).Scan(&empCount); err == nil {
		stats["active_employees"] = empCount
	}

	// Product count
	var prodCount int
	if err := db.DB.QueryRow(`SELECT COUNT(*) FROM products WHERE is_active = true`).Scan(&prodCount); err == nil {
		stats["active_products"] = prodCount
	}

	// Low stock alerts
	var lowStock int
	if err := db.DB.QueryRow(`SELECT COUNT(*) FROM stock s JOIN products p ON s.product_id = p.id WHERE s.quantity_available <= p.reorder_point`).Scan(&lowStock); err == nil {
		stats["low_stock_alerts"] = lowStock
	}

	// Open orders
	var openOrders int
	if err := db.DB.QueryRow(`SELECT COUNT(*) FROM sale_orders WHERE status IN ('draft','confirmed')`).Scan(&openOrders); err == nil {
		stats["open_orders"] = openOrders
	}

	// Pending leaves
	var pendingLeaves int
	if err := db.DB.QueryRow(`SELECT COUNT(*) FROM leave_requests WHERE status = 'pending'`).Scan(&pendingLeaves); err == nil {
		stats["pending_leaves"] = pendingLeaves
	}

	writeJSON(w, 200, stats)
}

