package src

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
)

// CRUD provides generic create/read/update/delete handlers for any SQL table.
// Every addon module uses these — no need to duplicate handler logic.
type CRUD struct {
	DB *DB
}

// NewCRUD creates a CRUD handler set backed by the given DB.
func NewCRUD(db *DB) *CRUD { return &CRUD{DB: db} }

// List returns all rows from a table with pagination.
func (c *CRUD) List(table, cols string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		if limit <= 0 || limit > 500 {
			limit = 50
		}
		offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

		rows, err := c.DB.Query(r.Context(),
			"SELECT "+cols+" FROM "+table+" ORDER BY created_at DESC LIMIT $1 OFFSET $2",
			limit, offset)
		if err != nil {
			JSONERR(w, 500, err.Error())
			return
		}
		defer rows.Close()

		colNames, _ := rows.Columns()
		result := make([]map[string]any, 0)
		for rows.Next() {
			vals := make([]any, len(colNames))
			ptrs := make([]any, len(colNames))
			for i := range vals {
				ptrs[i] = &vals[i]
			}
			if err := rows.Scan(ptrs...); err != nil {
				continue
			}
			row := make(map[string]any, len(colNames))
			for i, cName := range colNames {
				row[cName] = vals[i]
			}
			result = append(result, row)
		}
		JSON(w, 200, result)
	}
}

// Get returns a single row by id.
func (c *CRUD) Get(table string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		rows, err := c.DB.Query(r.Context(), "SELECT * FROM "+table+" WHERE id=$1", id)
		if err != nil {
			JSONERR(w, 500, err.Error())
			return
		}
		defer rows.Close()

		colNames, _ := rows.Columns()
		if !rows.Next() {
			JSONERR(w, 404, "not found")
			return
		}
		vals := make([]any, len(colNames))
		ptrs := make([]any, len(colNames))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			JSONERR(w, 500, err.Error())
			return
		}
		row := make(map[string]any, len(colNames))
		for i, cName := range colNames {
			row[cName] = vals[i]
		}
		JSON(w, 200, row)
	}
}

// Create inserts a row from the JSON body and returns the new id.
func (c *CRUD) Create(table string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			JSONERR(w, 400, "invalid json")
			return
		}
		cols, vals, phs := BuildInsert(body)
		var id string
		err := c.DB.QueryRow(r.Context(),
			"INSERT INTO "+table+" ("+cols+") VALUES ("+phs+") RETURNING id",
			vals...,
		).Scan(&id)
		if err != nil {
			JSONERR(w, 500, err.Error())
			return
		}
		JSON(w, 201, map[string]string{"id": id})
	}
}

// Update modifies a row by id from the JSON body.
func (c *CRUD) Update(table string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			JSONERR(w, 400, "invalid json")
			return
		}
		set, vals := BuildUpdate(body)
		vals = append(vals, id)
		_, err := c.DB.Exec(r.Context(),
			"UPDATE "+table+" SET "+set+",updated_at=now() WHERE id=$"+strconv.Itoa(len(vals)),
			vals...,
		)
		if err != nil {
			JSONERR(w, 500, err.Error())
			return
		}
		JSON(w, 200, map[string]string{"status": "updated"})
	}
}

// Delete removes a row by id.
func (c *CRUD) Delete(table string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		_, err := c.DB.Exec(r.Context(), "DELETE FROM "+table+" WHERE id=$1", id)
		if err != nil {
			JSONERR(w, 500, err.Error())
			return
		}
		JSON(w, 200, map[string]string{"status": "deleted"})
	}
}

// ── SQL builder helpers ─────────────────────────────────────────────

// BuildInsert converts a map to column names, values, and placeholder strings.
func BuildInsert(body map[string]any) (cols string, vals []any, phs string) {
	parts := make([]string, 0, len(body))
	phParts := make([]string, 0, len(body))
	vals = make([]any, 0, len(body))
	i := 1
	for k, v := range body {
		parts = append(parts, k)
		phParts = append(phParts, "$"+strconv.Itoa(i))
		vals = append(vals, v)
		i++
	}
	return strings.Join(parts, ","), vals, strings.Join(phParts, ",")
}

// BuildUpdate converts a map to a SET clause and values.
func BuildUpdate(body map[string]any) (set string, vals []any) {
	parts := make([]string, 0, len(body))
	vals = make([]any, 0, len(body))
	i := 1
	for k, v := range body {
		parts = append(parts, k+"=$"+strconv.Itoa(i))
		vals = append(vals, v)
		i++
	}
	return strings.Join(parts, ","), vals
}

// ── JSON helpers ────────────────────────────────────────────────────

// JSON writes a JSON response with the given status code.
func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// JSONERR writes an error JSON response.
func JSONERR(w http.ResponseWriter, status int, msg string) {
	JSON(w, status, map[string]string{"error": msg})
}

// RegisterCRUDRoutes mounts standard CRUD endpoints for a resource.
func (c *CRUD) RegisterCRUDRoutes(r chi.Router, path, table, listCols string) {
	r.Get(path, c.List(table, listCols))
	r.Post(path, c.Create(table))
	r.Get(path+"/{id}", c.Get(table))
	r.Put(path+"/{id}", c.Update(table))
	r.Delete(path+"/{id}", c.Delete(table))
}
