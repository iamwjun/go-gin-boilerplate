package repository

import (
	"context"
	"encoding/json"

	"go-gin-boilerplate/internal/model"
	"go-gin-boilerplate/pkg/database"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

const SystemInfoCacheKey = "system:info"

type SystemInfoRepository interface {
	Get(ctx context.Context) (*model.SystemInfo, error)
}

type systemInfoCache interface {
	Get(ctx context.Context, key string) ([]byte, error)
	Set(ctx context.Context, key string, value []byte) error
}

type systemInfoStore interface {
	GetByID(id uint8) (*model.SystemInfo, error)
}

type systemInfoRepo struct {
	cache systemInfoCache
	store systemInfoStore
}

type redisSystemInfoCache struct {
	client *redis.Client
}

func (c *redisSystemInfoCache) Get(ctx context.Context, key string) ([]byte, error) {
	return c.client.Get(ctx, key).Bytes()
}

func (c *redisSystemInfoCache) Set(ctx context.Context, key string, value []byte) error {
	return c.client.Set(ctx, key, value, 0).Err()
}

type gormSystemInfoStore struct {
	db *gorm.DB
}

func (s *gormSystemInfoStore) GetByID(id uint8) (*model.SystemInfo, error) {
	var info model.SystemInfo
	if err := s.db.First(&info, id).Error; err != nil {
		return nil, err
	}
	return &info, nil
}

func NewSystemInfoRepository() SystemInfoRepository {
	var cache systemInfoCache
	if database.RDB != nil {
		cache = &redisSystemInfoCache{client: database.RDB}
	}

	var store systemInfoStore
	if database.DB != nil {
		store = &gormSystemInfoStore{db: database.DB}
	}

	return &systemInfoRepo{cache: cache, store: store}
}

func (r *systemInfoRepo) Get(ctx context.Context) (*model.SystemInfo, error) {
	if r.cache != nil {
		cached, err := r.cache.Get(ctx, SystemInfoCacheKey)
		if err == nil {
			var info model.SystemInfo
			if json.Unmarshal(cached, &info) == nil && info.ID == 1 {
				return &info, nil
			}
		}
		// 缓存缺失、损坏或 Redis 故障时回退数据库。
	}

	if r.store == nil {
		return nil, ErrDatabaseNotInitialized
	}

	info, err := r.store.GetByID(1)
	if err != nil {
		return nil, err
	}

	if r.cache != nil {
		if payload, err := json.Marshal(info); err == nil {
			// 系统信息由版本更新流程主动刷新或删除，不设置过期时间。
			_ = r.cache.Set(ctx, SystemInfoCacheKey, payload)
		}
	}

	return info, nil
}
