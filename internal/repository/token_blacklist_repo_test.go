package repository

import (
	"context"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

type fakeTokenBlacklistRedisClient struct {
	key        string
	value      interface{}
	expiration time.Duration
	exists     int64
	err        error
}

func (c *fakeTokenBlacklistRedisClient) Set(
	ctx context.Context,
	key string,
	value interface{},
	expiration time.Duration,
) *redis.StatusCmd {
	c.key = key
	c.value = value
	c.expiration = expiration
	cmd := redis.NewStatusCmd(ctx)
	cmd.SetVal("OK")
	cmd.SetErr(c.err)
	return cmd
}

func (c *fakeTokenBlacklistRedisClient) Exists(ctx context.Context, keys ...string) *redis.IntCmd {
	if len(keys) > 0 {
		c.key = keys[0]
	}
	cmd := redis.NewIntCmd(ctx)
	cmd.SetVal(c.exists)
	cmd.SetErr(c.err)
	return cmd
}

func TestTokenBlacklistRepositoryRevokeUsesTokenExpirationAsTTL(t *testing.T) {
	client := &fakeTokenBlacklistRedisClient{}
	repo := &redisTokenBlacklistRepository{client: client}
	expiresAt := time.Now().Add(time.Hour)

	if err := repo.Revoke(context.Background(), "access-token", expiresAt); err != nil {
		t.Fatalf("Revoke() error = %v", err)
	}

	if client.key != tokenBlacklistKey("access-token") {
		t.Fatalf("redis key = %q, want hashed token blacklist key", client.key)
	}
	if client.value != "access-token" {
		t.Fatalf("redis value = %v, want access-token", client.value)
	}
	if client.expiration <= 59*time.Minute || client.expiration > time.Hour {
		t.Fatalf("redis expiration = %v, want remaining token lifetime", client.expiration)
	}
}

func TestTokenBlacklistRepositoryIsRevoked(t *testing.T) {
	client := &fakeTokenBlacklistRedisClient{exists: 1}
	repo := &redisTokenBlacklistRepository{client: client}

	revoked, err := repo.IsRevoked(context.Background(), "access-token")
	if err != nil {
		t.Fatalf("IsRevoked() error = %v", err)
	}
	if !revoked {
		t.Fatal("IsRevoked() = false, want true")
	}
	if client.key != tokenBlacklistKey("access-token") {
		t.Fatalf("redis key = %q, want hashed token blacklist key", client.key)
	}
}
