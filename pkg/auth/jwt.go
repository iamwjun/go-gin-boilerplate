package auth

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"sync"
	"time"
)

var (
	ErrInvalidToken  = errors.New("invalid token")
	ErrTokenExpired  = errors.New("token expired")
	ErrMissingSecret = errors.New("security.jwt_secret must be at least 32 characters")
)

var (
	secretMu         sync.RWMutex
	configuredSecret string
)

type Claims struct {
	UserID       uint64 `json:"user_id"`
	TokenVersion uint64 `json:"token_version"`
	Exp          int64  `json:"exp"`
	Iat          int64  `json:"iat"`
}

type tokenHeader struct {
	Alg string `json:"alg"`
	Enc string `json:"enc"`
	Typ string `json:"typ"`
}

func SetSecret(value string) {
	secretMu.Lock()
	defer secretMu.Unlock()
	configuredSecret = strings.TrimSpace(value)
}

func ValidateSecret() error {
	if len(secret()) < 32 {
		return ErrMissingSecret
	}
	return nil
}

func GenerateToken(userID uint64, tokenVersion uint64, ttl time.Duration) (string, time.Time, error) {
	if err := ValidateSecret(); err != nil {
		return "", time.Time{}, err
	}

	now := time.Now()
	expiresAt := now.Add(ttl)

	header := tokenHeader{Alg: "dir", Enc: "A256GCM", Typ: "JWT"}
	claims := Claims{
		UserID:       userID,
		TokenVersion: tokenVersion,
		Exp:          expiresAt.Unix(),
		Iat:          now.Unix(),
	}

	headerJSON, err := json.Marshal(header)
	if err != nil {
		return "", time.Time{}, err
	}
	claimsJSON, err := json.Marshal(claims)
	if err != nil {
		return "", time.Time{}, err
	}

	headerPart := base64.RawURLEncoding.EncodeToString(headerJSON)
	iv, err := randomBytes(12)
	if err != nil {
		return "", time.Time{}, err
	}
	gcm, err := newGCM()
	if err != nil {
		return "", time.Time{}, err
	}
	sealed := gcm.Seal(nil, iv, claimsJSON, []byte(headerPart))
	tagStart := len(sealed) - gcm.Overhead()
	ciphertext := sealed[:tagStart]
	tag := sealed[tagStart:]

	return strings.Join([]string{
		headerPart,
		"",
		base64.RawURLEncoding.EncodeToString(iv),
		base64.RawURLEncoding.EncodeToString(ciphertext),
		base64.RawURLEncoding.EncodeToString(tag),
	}, "."), expiresAt, nil
}

func ParseToken(token string) (*Claims, error) {
	if err := ValidateSecret(); err != nil {
		return nil, err
	}

	parts := strings.Split(token, ".")
	if len(parts) != 5 || parts[1] != "" {
		return nil, ErrInvalidToken
	}

	headerPayload, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, ErrInvalidToken
	}
	var header tokenHeader
	if err := json.Unmarshal(headerPayload, &header); err != nil {
		return nil, ErrInvalidToken
	}
	if header.Alg != "dir" || header.Enc != "A256GCM" || header.Typ != "JWT" {
		return nil, ErrInvalidToken
	}

	iv, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return nil, ErrInvalidToken
	}
	ciphertext, err := base64.RawURLEncoding.DecodeString(parts[3])
	if err != nil {
		return nil, ErrInvalidToken
	}
	tag, err := base64.RawURLEncoding.DecodeString(parts[4])
	if err != nil {
		return nil, ErrInvalidToken
	}
	gcm, err := newGCM()
	if err != nil {
		return nil, err
	}
	sealed := append(ciphertext, tag...)
	payload, err := gcm.Open(nil, iv, sealed, []byte(parts[0]))
	if err != nil {
		return nil, ErrInvalidToken
	}

	var claims Claims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return nil, ErrInvalidToken
	}
	if claims.UserID == 0 || claims.TokenVersion <= 0 || claims.Exp == 0 || claims.Iat == 0 {
		return nil, ErrInvalidToken
	}
	now := time.Now().Unix()
	if claims.Iat > now+60 {
		return nil, ErrInvalidToken
	}
	if now >= claims.Exp {
		return nil, ErrTokenExpired
	}

	return &claims, nil
}

func newGCM() (cipher.AEAD, error) {
	key := sha256.Sum256([]byte(secret()))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

func randomBytes(size int) ([]byte, error) {
	data := make([]byte, size)
	if _, err := io.ReadFull(rand.Reader, data); err != nil {
		return nil, err
	}
	return data, nil
}

func secret() string {
	secretMu.RLock()
	defer secretMu.RUnlock()
	return configuredSecret
}

func FormatExpiresAt(exp int64) string {
	return time.Unix(exp, 0).Format(time.RFC3339)
}
