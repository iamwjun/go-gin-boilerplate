package repository

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"go-gin-boilerplate/internal/model"
	"go-gin-boilerplate/pkg/database"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const SystemInfoCacheKey = "system:info"

var (
	ErrRedisNotInitialized           = errors.New("redis not initialized")
	ErrSystemInfoVersionNotIncreased = errors.New("system info version must be greater than current value")
)

type SystemInfoRepository interface {
	Get(ctx context.Context) (*model.SystemInfo, error)
	Update(ctx context.Context, update model.SystemInfoUpdate) (*model.SystemInfo, error)
}

type systemInfoCache interface {
	Get(ctx context.Context, key string) ([]byte, error)
	Set(ctx context.Context, key string, value []byte) error
	Delete(ctx context.Context, key string) error
}

type systemInfoStore interface {
	GetByID(id uint8) (*model.SystemInfo, error)
	Update(ctx context.Context, id uint8, update model.SystemInfoUpdate) (*model.SystemInfo, error)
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

func (c *redisSystemInfoCache) Delete(ctx context.Context, key string) error {
	return c.client.Del(ctx, key).Err()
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

func (s *gormSystemInfoStore) Update(
	ctx context.Context,
	id uint8,
	update model.SystemInfoUpdate,
) (*model.SystemInfo, error) {
	changes := make(map[string]interface{}, 5)
	if update.SystemName != nil {
		changes["system_name"] = *update.SystemName
	}
	if update.SystemVersion != nil {
		changes["system_version"] = *update.SystemVersion
	}
	if update.TokenVersion != nil {
		changes["token_version"] = *update.TokenVersion
	}
	if update.GlobalDictionaryVersion != nil {
		changes["global_dictionary_version"] = *update.GlobalDictionaryVersion
	}
	if update.RolePermissionVersion != nil {
		changes["role_permission_version"] = *update.RolePermissionVersion
	}

	var info model.SystemInfo
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&info, id).Error; err != nil {
			return err
		}
		if !versionsIncrease(&info, update) {
			return ErrSystemInfoVersionNotIncreased
		}
		if err := tx.Model(&model.SystemInfo{}).
			Where("id = ?", id).
			Updates(changes).Error; err != nil {
			return err
		}
		return tx.First(&info, id).Error
	})
	if err != nil {
		return nil, err
	}
	return &info, nil
}

func versionsIncrease(current *model.SystemInfo, update model.SystemInfoUpdate) bool {
	return (update.SystemVersion == nil || *update.SystemVersion > current.SystemVersion) &&
		(update.TokenVersion == nil || *update.TokenVersion > current.TokenVersion) &&
		(update.GlobalDictionaryVersion == nil ||
			*update.GlobalDictionaryVersion > current.GlobalDictionaryVersion) &&
		(update.RolePermissionVersion == nil ||
			*update.RolePermissionVersion > current.RolePermissionVersion)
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

func (r *systemInfoRepo) Update(
	ctx context.Context,
	update model.SystemInfoUpdate,
) (*model.SystemInfo, error) {
	if r.store == nil {
		return nil, ErrDatabaseNotInitialized
	}

	info, err := r.store.Update(ctx, 1, update)
	if err != nil {
		return nil, err
	}
	if r.cache == nil {
		return nil, ErrRedisNotInitialized
	}

	payload, err := json.Marshal(info)
	if err != nil {
		return nil, err
	}

	cacheCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if err := r.cache.Set(cacheCtx, SystemInfoCacheKey, payload); err != nil {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cleanupCancel()
		_ = r.cache.Delete(cleanupCtx, SystemInfoCacheKey)
		return nil, err
	}
	return info, nil
}
