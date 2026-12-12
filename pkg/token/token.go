package token

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
)

const (
	// MinKeyLength is the smallest HMAC key accepted for signing.
	MinKeyLength = 16

	// DefaultExpire is used when New is given a non-positive lifetime.
	DefaultExpire = 2 * time.Hour

	bearerPrefix = "Bearer "
)

var (
	// ErrMissingHeader is returned when the Authorization header is absent or
	// malformed.
	ErrMissingHeader = errors.New("token: authorization header must be `Bearer <token>`")

	// ErrInvalidToken is returned when a token does not carry a usable identity.
	ErrInvalidToken = errors.New("token: invalid token")
)

// Token issues and verifies HS256 JSON web tokens.
//
// It replaces the former package-level singleton: the signing key is explicit
// configuration, there is no built-in default secret, and the lifetime is
// configurable instead of being hard-coded to ~11 years.
type Token struct {
	key         []byte
	identityKey string
	expire      time.Duration
}

// New builds a signer. A missing or short key is an error rather than a silent
// fallback to a well-known secret.
func New(key, identityKey string, expire time.Duration) (*Token, error) {
	if len(key) < MinKeyLength {
		return nil, fmt.Errorf("token: key must be at least %d characters", MinKeyLength)
	}
	if identityKey == "" {
		return nil, errors.New("token: identity key must not be empty")
	}
	if expire <= 0 {
		expire = DefaultExpire
	}
	return &Token{key: []byte(key), identityKey: identityKey, expire: expire}, nil
}

// Sign issues a token whose claims carry identity.
func (t *Token) Sign(identity string) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		t.identityKey: identity,
		"nbf":         now.Unix(),
		"iat":         now.Unix(),
		"exp":         now.Add(t.expire).Unix(),
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(t.key)
	if err != nil {
		return "", fmt.Errorf("token: sign: %w", err)
	}
	return signed, nil
}

// Parse verifies a token and returns the identity it carries.
func (t *Token) Parse(tokenString string) (string, error) {
	claims := jwt.MapClaims{}
	parsed, err := jwt.ParseWithClaims(tokenString, claims, func(*jwt.Token) (any, error) {
		return t.key, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil {
		return "", fmt.Errorf("token: parse: %w", err)
	}
	if !parsed.Valid {
		return "", ErrInvalidToken
	}
	// Parse only validates exp when the claim is present; require it so a token
	// can never be issued without a lifetime.
	if _, ok := claims["exp"]; !ok {
		return "", ErrInvalidToken
	}

	identity, ok := claims[t.identityKey].(string)
	if !ok || identity == "" {
		return "", ErrInvalidToken
	}
	return identity, nil
}

// ParseRequest extracts and verifies the bearer token from a request.
func (t *Token) ParseRequest(c *gin.Context) (string, error) {
	raw, ok := strings.CutPrefix(c.GetHeader("Authorization"), bearerPrefix)
	if !ok || raw == "" {
		return "", ErrMissingHeader
	}
	return t.Parse(raw)
}
