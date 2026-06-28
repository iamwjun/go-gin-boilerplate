package repository

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"go-gin-boilerplate/pkg/database"

	"github.com/redis/go-redis/v9"
)

const tokenBlacklistKeyPrefix = "auth:token:blacklist:"

var ErrTokenAlreadyExpired = errors.New("token already expired")

type TokenBlacklistRepository interface {
	Revoke(ctx context.Context, token string, expiresAt time.Time) error
	IsRevoked(ctx context.Context, token string) (bool, error)
}

type tokenBlacklistRedisClient interface {
	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) *redis.StatusCmd
	Exists(ctx context.Context, keys ...string) *redis.IntCmd
}

type redisTokenBlacklistRepository struct {
	client tokenBlacklistRedisClient
}

func NewTokenBlacklistRepository() TokenBlacklistRepository {
	return &redisTokenBlacklistRepository{client: database.RDB}
}

func (r *redisTokenBlacklistRepository) Revoke(ctx context.Context, token string, expiresAt time.Time) error {
	ttl := time.Until(expiresAt)
	if ttl <= 0 {
		return ErrTokenAlreadyExpired
	}

	return r.client.Set(ctx, tokenBlacklistKey(token), token, ttl).Err()
}

func (r *redisTokenBlacklistRepository) IsRevoked(ctx context.Context, token string) (bool, error) {
	count, err := r.client.Exists(ctx, tokenBlacklistKey(token)).Result()
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func tokenBlacklistKey(token string) string {
	sum := sha256.Sum256([]byte(token))
	return tokenBlacklistKeyPrefix + hex.EncodeToString(sum[:])
}
