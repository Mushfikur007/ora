// Package auth handles JWT token generation, validation, and blacklisting.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"ora-erp/kernel/internal/store"
)

var (
	ErrInvalidToken  = errors.New("invalid token")
	ErrTokenExpired  = errors.New("token expired")
	ErrTokenRevoked  = errors.New("token revoked")
)

// Claims extends JWT standard claims with ORA-specific fields.
type Claims struct {
	jwt.RegisteredClaims
	UserID   string   `json:"uid"`
	TenantID string   `json:"tid"`
	Roles    []string `json:"roles"`
	Email    string   `json:"email"`
}

// TokenPair holds access + refresh tokens.
type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
	TokenType    string `json:"token_type"`
}

// JWTConfig holds token configuration.
type JWTConfig struct {
	Secret          string        // HMAC secret (HS256) — for simplicity; swap to RSA for prod
	AccessTokenTTL  time.Duration // default 15m
	RefreshTokenTTL time.Duration // default 7d
	Issuer          string        // "ora-kernel"
}

// JWTManager handles token lifecycle.
type JWTManager struct {
	cfg   JWTConfig
	store *store.RedisStore
}

// NewJWTManager creates a JWTManager.
func NewJWTManager(cfg JWTConfig, s *store.RedisStore) *JWTManager {
	if cfg.AccessTokenTTL == 0 {
		cfg.AccessTokenTTL = 15 * time.Minute
	}
	if cfg.RefreshTokenTTL == 0 {
		cfg.RefreshTokenTTL = 7 * 24 * time.Hour
	}
	if cfg.Issuer == "" {
		cfg.Issuer = "ora-kernel"
	}
	return &JWTManager{cfg: cfg, store: s}
}

// GenerateTokenPair creates an access token + refresh token for a user.
func (m *JWTManager) GenerateTokenPair(userID, tenantID, email string, roles []string) (*TokenPair, error) {
	jti := uuid.New().String()
	now := time.Now()

	claims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        jti,
			Subject:   userID,
			Issuer:    m.cfg.Issuer,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(m.cfg.AccessTokenTTL)),
		},
		UserID:   userID,
		TenantID: tenantID,
		Roles:    roles,
		Email:    email,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	accessToken, err := token.SignedString([]byte(m.cfg.Secret))
	if err != nil {
		return nil, fmt.Errorf("sign access token: %w", err)
	}

	// Refresh token is an opaque 256-bit random value.
	refreshBytes := make([]byte, 32)
	if _, err := rand.Read(refreshBytes); err != nil {
		return nil, fmt.Errorf("generate refresh token: %w", err)
	}
	refreshToken := hex.EncodeToString(refreshBytes)

	// Store refresh token hash → session mapping.
	refreshHash := hashToken(refreshToken)
	session := map[string]interface{}{
		"user_id":    userID,
		"tenant_id":  tenantID,
		"jti":        jti,
		"created_at": now.Unix(),
		"expires_at": now.Add(m.cfg.RefreshTokenTTL).Unix(),
	}

	ctx := context.Background()
	key := store.KeyRefreshToken(refreshHash)
	if err := m.store.HSet(ctx, key, session); err != nil {
		return nil, fmt.Errorf("store refresh token: %w", err)
	}
	if err := m.store.Expire(ctx, key, m.cfg.RefreshTokenTTL); err != nil {
		return nil, fmt.Errorf("set refresh token ttl: %w", err)
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(m.cfg.AccessTokenTTL.Seconds()),
		TokenType:    "Bearer",
	}, nil
}

// ValidateAccessToken parses and validates an access token.
func (m *JWTManager) ValidateAccessToken(ctx context.Context, tokenStr string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(m.cfg.Secret), nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrTokenExpired
		}
		return nil, ErrInvalidToken
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, ErrInvalidToken
	}

	// Check blacklist.
	blacklisted, err := m.store.Exists(ctx, store.KeyBlacklist(claims.ID))
	if err != nil && !errors.Is(err, redis.Nil) {
		return nil, fmt.Errorf("check blacklist: %w", err)
	}
	if blacklisted {
		return nil, ErrTokenRevoked
	}

	return claims, nil
}

// RevokeToken adds a token's JTI to the blacklist for its remaining TTL.
func (m *JWTManager) RevokeToken(ctx context.Context, claims *Claims) error {
	remaining := time.Until(claims.ExpiresAt.Time)
	if remaining <= 0 {
		return nil // already expired
	}
	return m.store.Set(ctx, store.KeyBlacklist(claims.ID), "1", remaining)
}

// ValidateRefreshToken looks up the refresh token hash and returns session info.
func (m *JWTManager) ValidateRefreshToken(ctx context.Context, refreshToken string) (map[string]string, error) {
	h := hashToken(refreshToken)
	key := store.KeyRefreshToken(h)

	session, err := m.store.HGetAll(ctx, key)
	if err != nil {
		return nil, fmt.Errorf("get refresh session: %w", err)
	}
	if len(session) == 0 {
		return nil, ErrInvalidToken
	}

	return session, nil
}

// RevokeRefreshToken deletes a refresh token session.
func (m *JWTManager) RevokeRefreshToken(ctx context.Context, refreshToken string) error {
	h := hashToken(refreshToken)
	return m.store.Del(ctx, store.KeyRefreshToken(h))
}

func hashToken(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}
