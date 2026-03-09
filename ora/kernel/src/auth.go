package src

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// ── Errors ──────────────────────────────────────────────────────────

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserNotFound       = errors.New("user not found")
	ErrUserInactive       = errors.New("user is inactive")
	ErrTokenExpired       = errors.New("token expired")
	ErrTokenInvalid       = errors.New("token invalid")
	ErrForbidden          = errors.New("forbidden")
)

// ── JWT Claims ──────────────────────────────────────────────────────

// Claims are the JWT payload stored in access tokens.
type Claims struct {
	UserID   string `json:"uid"`
	Email    string `json:"email"`
	Role     string `json:"role"`
	IsActive bool   `json:"active"`
	jwt.RegisteredClaims
}

// ── Auth Service ────────────────────────────────────────────────────

// Auth handles authentication and authorization using CockroachDB + JWT.
type Auth struct {
	db     *DB
	cache  *Cache
	cfg    AuthConfig
	logger *slog.Logger
}

// NewAuth creates the auth service.
func NewAuth(db *DB, cache *Cache, cfg AuthConfig, logger *slog.Logger) *Auth {
	return &Auth{db: db, cache: cache, cfg: cfg, logger: logger}
}

// HashPassword hashes a plaintext password with bcrypt.
func (a *Auth) HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), a.cfg.BcryptCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(hash), nil
}

// CheckPassword verifies a password against a bcrypt hash.
func (a *Auth) CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// Login authenticates a user by email/password and returns access + refresh tokens.
func (a *Auth) Login(ctx context.Context, email, password string) (accessToken, refreshToken string, err error) {
	var (
		id           string
		passwordHash string
		role         string
		isActive     bool
	)

	err = a.db.QueryRow(ctx,
		`SELECT id, password_hash, role, is_active FROM users WHERE email = $1`,
		email,
	).Scan(&id, &passwordHash, &role, &isActive)

	if err == sql.ErrNoRows {
		return "", "", ErrInvalidCredentials
	}
	if err != nil {
		return "", "", fmt.Errorf("query user: %w", err)
	}

	if !isActive {
		return "", "", ErrUserInactive
	}

	if !a.CheckPassword(passwordHash, password) {
		return "", "", ErrInvalidCredentials
	}

	// Update last login.
	_, _ = a.db.Exec(ctx, `UPDATE users SET updated_at = now() WHERE id = $1`, id)

	accessToken, err = a.generateToken(id, email, role, a.cfg.AccessTokenExpiry)
	if err != nil {
		return "", "", err
	}

	refreshToken, err = a.generateToken(id, email, role, a.cfg.RefreshTokenExpiry)
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

// ValidateToken parses and validates a JWT token string.
func (a *Auth) ValidateToken(tokenStr string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(a.cfg.JWTSecret), nil
	})
	if err != nil {
		return nil, ErrTokenInvalid
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, ErrTokenInvalid
	}

	return claims, nil
}

// CreateUser inserts a new user into the database (raw SQL).
func (a *Auth) CreateUser(ctx context.Context, username, email, password, role string) (string, error) {
	hash, err := a.HashPassword(password)
	if err != nil {
		return "", err
	}

	id := uuid.New().String()
	_, err = a.db.Exec(ctx,
		`INSERT INTO users (id, username, email, password_hash, role, is_active, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, true, now(), now())`,
		id, username, email, hash, role,
	)
	if err != nil {
		return "", fmt.Errorf("insert user: %w", err)
	}

	return id, nil
}

func (a *Auth) generateToken(userID, email, role string, expiry time.Duration) (string, error) {
	now := time.Now().UTC()
	claims := Claims{
		UserID:   userID,
		Email:    email,
		Role:     role,
		IsActive: true,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "ora-kernel",
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(expiry)),
			ID:        uuid.New().String(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(a.cfg.JWTSecret))
}

// ── Auth Middleware ─────────────────────────────────────────────────

// contextKey is an unexported type for context keys to avoid collisions.
type contextKey int

const (
	ctxClaims contextKey = iota
)

// ClaimsFromContext extracts JWT claims from the request context.
func ClaimsFromContext(ctx context.Context) (*Claims, bool) {
	c, ok := ctx.Value(ctxClaims).(*Claims)
	return c, ok
}

// AuthMiddleware validates JWT tokens on incoming requests.
func AuthMiddleware(auth *Auth) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if header == "" {
				httpError(w, http.StatusUnauthorized, "missing authorization header")
				return
			}

			tokenStr := strings.TrimPrefix(header, "Bearer ")
			if tokenStr == header {
				httpError(w, http.StatusUnauthorized, "invalid authorization format")
				return
			}

			claims, err := auth.ValidateToken(tokenStr)
			if err != nil {
				httpError(w, http.StatusUnauthorized, "invalid token")
				return
			}

			ctx := context.WithValue(r.Context(), ctxClaims, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireRole returns middleware that checks the user's role.
func RequireRole(roles ...string) func(http.Handler) http.Handler {
	roleSet := make(map[string]bool, len(roles))
	for _, r := range roles {
		roleSet[r] = true
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := ClaimsFromContext(r.Context())
			if !ok {
				httpError(w, http.StatusUnauthorized, "not authenticated")
				return
			}

			if !roleSet[claims.Role] {
				httpError(w, http.StatusForbidden, "insufficient permissions")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// ── RBAC (Permission-based) ────────────────────────────────────────

// Permission represents a module-level permission row.
type Permission struct {
	ID        string `json:"id"`
	Role      string `json:"role"`
	ModuleID  string `json:"module_id"`
	CanCreate bool   `json:"can_create"`
	CanRead   bool   `json:"can_read"`
	CanUpdate bool   `json:"can_update"`
	CanDelete bool   `json:"can_delete"`
}

// CheckPermission verifies that a role has the given action on a module (raw SQL).
func (a *Auth) CheckPermission(ctx context.Context, role, moduleID, action string) (bool, error) {
	var column string
	switch action {
	case "create":
		column = "can_create"
	case "read":
		column = "can_read"
	case "update":
		column = "can_update"
	case "delete":
		column = "can_delete"
	default:
		return false, fmt.Errorf("unknown action: %s", action)
	}

	var allowed bool
	query := fmt.Sprintf(`SELECT %s FROM permissions WHERE role = $1 AND module_id = $2`, column)
	err := a.db.QueryRow(ctx, query, role, moduleID).Scan(&allowed)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("check permission: %w", err)
	}

	return allowed, nil
}

// ── Auth HTTP Handlers ──────────────────────────────────────────────

// RegisterAuthRoutes mounts auth routes on a Chi router.
func RegisterAuthRoutes(r chi.Router, auth *Auth) {
	r.Post("/api/v1/auth/login", handleLogin(auth))
	r.Post("/api/v1/auth/register", handleRegister(auth))
	r.Group(func(r chi.Router) {
		r.Use(AuthMiddleware(auth))
		r.Get("/api/v1/auth/me", handleMe(auth))
	})
}

func handleLogin(auth *Auth) http.HandlerFunc {
	type req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	return func(w http.ResponseWriter, r *http.Request) {
		var body req
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			httpError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		access, refresh, err := auth.Login(r.Context(), body.Email, body.Password)
		if err != nil {
			switch {
			case errors.Is(err, ErrInvalidCredentials), errors.Is(err, ErrUserInactive):
				httpError(w, http.StatusUnauthorized, err.Error())
			default:
				httpError(w, http.StatusInternalServerError, "internal error")
			}
			return
		}

		httpJSON(w, http.StatusOK, map[string]string{
			"access_token":  access,
			"refresh_token": refresh,
		})
	}
}

func handleRegister(auth *Auth) http.HandlerFunc {
	type req struct {
		Username string `json:"username"`
		Email    string `json:"email"`
		Password string `json:"password"`
		Role     string `json:"role"`
	}

	return func(w http.ResponseWriter, r *http.Request) {
		var body req
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			httpError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		if body.Role == "" {
			body.Role = "user"
		}

		id, err := auth.CreateUser(r.Context(), body.Username, body.Email, body.Password, body.Role)
		if err != nil {
			httpError(w, http.StatusInternalServerError, "failed to create user")
			return
		}

		httpJSON(w, http.StatusCreated, map[string]string{"id": id})
	}
}

func handleMe(auth *Auth) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims, ok := ClaimsFromContext(r.Context())
		if !ok {
			httpError(w, http.StatusUnauthorized, "not authenticated")
			return
		}

		var username, email, role string
		var isActive bool
		var createdAt time.Time

		err := auth.db.QueryRow(r.Context(),
			`SELECT username, email, role, is_active, created_at FROM users WHERE id = $1`,
			claims.UserID,
		).Scan(&username, &email, &role, &isActive, &createdAt)
		if err != nil {
			httpError(w, http.StatusNotFound, "user not found")
			return
		}

		httpJSON(w, http.StatusOK, map[string]any{
			"id":         claims.UserID,
			"username":   username,
			"email":      email,
			"role":       role,
			"is_active":  isActive,
			"created_at": createdAt,
		})
	}
}

// ── HTTP helpers ────────────────────────────────────────────────────

func httpJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func httpError(w http.ResponseWriter, status int, msg string) {
	httpJSON(w, status, map[string]string{"error": msg})
}
