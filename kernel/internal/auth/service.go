package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"

	"ora-erp/kernel/internal/store"
)

var (
	ErrUserNotFound    = errors.New("user not found")
	ErrInvalidPassword = errors.New("invalid password")
	ErrEmailTaken      = errors.New("email already registered")
	ErrAccountLocked   = errors.New("account locked due to too many failed attempts")
	ErrAccountDisabled = errors.New("account disabled")
)

// User represents an authenticated identity.
type User struct {
	ID           string   `json:"id"`
	TenantID     string   `json:"tenant_id"`
	Email        string   `json:"email"`
	Name         string   `json:"name"`
	PasswordHash string   `json:"password_hash,omitempty"`
	Roles        []string `json:"roles"`
	Status       string   `json:"status"` // active, disabled, locked
	CreatedAt    int64    `json:"created_at"`
	UpdatedAt    int64    `json:"updated_at"`
}

// UserPublic is the safe-to-expose user representation.
type UserPublic struct {
	ID        string   `json:"id"`
	TenantID  string   `json:"tenant_id"`
	Email     string   `json:"email"`
	Name      string   `json:"name"`
	Roles     []string `json:"roles"`
	Status    string   `json:"status"`
	CreatedAt int64    `json:"created_at"`
}

// LoginRequest is the auth login payload.
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// RegisterRequest is the auth registration payload.
type RegisterRequest struct {
	TenantID string `json:"tenant_id"`
	Email    string `json:"email"`
	Name     string `json:"name"`
	Password string `json:"password"`
}

// Service handles authentication operations.
type Service struct {
	store  *store.RedisStore
	jwt    *JWTManager
	bcryptCost int
	maxAttempts int
	lockDuration time.Duration
}

// NewService creates an auth Service.
func NewService(s *store.RedisStore, jwt *JWTManager) *Service {
	return &Service{
		store:        s,
		jwt:          jwt,
		bcryptCost:   12,
		maxAttempts:  5,
		lockDuration: 15 * time.Minute,
	}
}

// Register creates a new user account.
func (svc *Service) Register(ctx context.Context, req RegisterRequest) (*UserPublic, *TokenPair, error) {
	// Check email uniqueness.
	exists, err := svc.store.Exists(ctx, store.KeyUserByEmail(req.Email))
	if err != nil && !errors.Is(err, redis.Nil) {
		return nil, nil, fmt.Errorf("check email: %w", err)
	}
	if exists {
		return nil, nil, ErrEmailTaken
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), svc.bcryptCost)
	if err != nil {
		return nil, nil, fmt.Errorf("hash password: %w", err)
	}

	now := time.Now().Unix()
	user := User{
		ID:           uuid.New().String(),
		TenantID:     req.TenantID,
		Email:        req.Email,
		Name:         req.Name,
		PasswordHash: string(hash),
		Roles:        []string{"user"},
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	data, err := json.Marshal(user)
	if err != nil {
		return nil, nil, fmt.Errorf("marshal user: %w", err)
	}

	pipe := svc.store.Pipeline()
	pipe.Set(ctx, store.KeyUser(user.ID), string(data), 0)
	pipe.Set(ctx, store.KeyUserByEmail(user.Email), user.ID, 0)
	pipe.SAdd(ctx, store.KeyTenantUsers(user.TenantID), user.ID)
	if _, err := pipe.Exec(ctx); err != nil {
		return nil, nil, fmt.Errorf("save user: %w", err)
	}

	tokens, err := svc.jwt.GenerateTokenPair(user.ID, user.TenantID, user.Email, user.Roles)
	if err != nil {
		return nil, nil, err
	}

	pub := toPublic(&user)
	return pub, tokens, nil
}

// Login authenticates a user and returns tokens.
func (svc *Service) Login(ctx context.Context, req LoginRequest) (*UserPublic, *TokenPair, error) {
	// Check brute-force lockout.
	attemptsKey := store.KeyLoginAttempts(req.Email)
	attempts, _ := svc.store.Get(ctx, attemptsKey)
	if attempts != "" {
		var count int
		fmt.Sscanf(attempts, "%d", &count)
		if count >= svc.maxAttempts {
			return nil, nil, ErrAccountLocked
		}
	}

	// Resolve email → user.
	userID, err := svc.store.Get(ctx, store.KeyUserByEmail(req.Email))
	if errors.Is(err, redis.Nil) {
		svc.recordFailedAttempt(ctx, req.Email)
		return nil, nil, ErrUserNotFound
	}
	if err != nil {
		return nil, nil, fmt.Errorf("lookup email: %w", err)
	}

	user, err := svc.getUserByID(ctx, userID)
	if err != nil {
		return nil, nil, err
	}

	if user.Status == "disabled" {
		return nil, nil, ErrAccountDisabled
	}
	if user.Status == "locked" {
		return nil, nil, ErrAccountLocked
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		svc.recordFailedAttempt(ctx, req.Email)
		return nil, nil, ErrInvalidPassword
	}

	// Clear failed attempts on success.
	svc.store.Del(ctx, attemptsKey)

	tokens, err := svc.jwt.GenerateTokenPair(user.ID, user.TenantID, user.Email, user.Roles)
	if err != nil {
		return nil, nil, err
	}

	pub := toPublic(user)
	return pub, tokens, nil
}

// Refresh validates a refresh token and issues new tokens.
func (svc *Service) Refresh(ctx context.Context, refreshToken string) (*TokenPair, error) {
	session, err := svc.jwt.ValidateRefreshToken(ctx, refreshToken)
	if err != nil {
		return nil, err
	}

	userID := session["user_id"]
	user, err := svc.getUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Revoke old refresh token (rotation).
	svc.jwt.RevokeRefreshToken(ctx, refreshToken)

	return svc.jwt.GenerateTokenPair(user.ID, user.TenantID, user.Email, user.Roles)
}

// Logout revokes the current access token and refresh token.
func (svc *Service) Logout(ctx context.Context, claims *Claims, refreshToken string) error {
	if err := svc.jwt.RevokeToken(ctx, claims); err != nil {
		return err
	}
	if refreshToken != "" {
		return svc.jwt.RevokeRefreshToken(ctx, refreshToken)
	}
	return nil
}

// GetUser returns the public user profile.
func (svc *Service) GetUser(ctx context.Context, userID string) (*UserPublic, error) {
	user, err := svc.getUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return toPublic(user), nil
}

// ListTenantUsers returns all users for a tenant.
func (svc *Service) ListTenantUsers(ctx context.Context, tenantID string) ([]*UserPublic, error) {
	ids, err := svc.store.SMembers(ctx, store.KeyTenantUsers(tenantID))
	if err != nil {
		return nil, fmt.Errorf("list tenant users: %w", err)
	}

	users := make([]*UserPublic, 0, len(ids))
	pipe := svc.store.Pipeline()
	cmds := make([]*redis.StringCmd, len(ids))
	for i, id := range ids {
		cmds[i] = pipe.Get(ctx, store.KeyUser(id))
	}
	pipe.Exec(ctx)

	for _, cmd := range cmds {
		data, err := cmd.Result()
		if err != nil {
			continue
		}
		var u User
		if json.Unmarshal([]byte(data), &u) == nil {
			users = append(users, toPublic(&u))
		}
	}
	return users, nil
}

// ──────────────────────── internal helpers ────────────────────────────

func (svc *Service) getUserByID(ctx context.Context, userID string) (*User, error) {
	data, err := svc.store.Get(ctx, store.KeyUser(userID))
	if errors.Is(err, redis.Nil) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get user %s: %w", userID, err)
	}
	var user User
	if err := json.Unmarshal([]byte(data), &user); err != nil {
		return nil, fmt.Errorf("unmarshal user: %w", err)
	}
	return &user, nil
}

func (svc *Service) recordFailedAttempt(ctx context.Context, email string) {
	key := store.KeyLoginAttempts(email)
	svc.store.Incr(ctx, key)
	svc.store.Expire(ctx, key, svc.lockDuration)
}

func toPublic(u *User) *UserPublic {
	return &UserPublic{
		ID:        u.ID,
		TenantID:  u.TenantID,
		Email:     u.Email,
		Name:      u.Name,
		Roles:     u.Roles,
		Status:    u.Status,
		CreatedAt: u.CreatedAt,
	}
}
