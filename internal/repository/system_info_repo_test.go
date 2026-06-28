package repository

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"

	"go-gin-boilerplate/internal/model"

	"github.com/redis/go-redis/v9"
)

type fakeSystemInfoCache struct {
	value    []byte
	getErr   error
	setErr   error
	setKey   string
	setValue []byte
}

func (c *fakeSystemInfoCache) Get(context.Context, string) ([]byte, error) {
	return c.value, c.getErr
}

func (c *fakeSystemInfoCache) Set(_ context.Context, key string, value []byte) error {
	c.setKey = key
	c.setValue = append([]byte(nil), value...)
	return c.setErr
}

type fakeSystemInfoStore struct {
	info  *model.SystemInfo
	err   error
	calls int
}

func (s *fakeSystemInfoStore) GetByID(uint8) (*model.SystemInfo, error) {
	s.calls++
	return s.info, s.err
}

func TestSystemInfoRepositoryReturnsCachedInfo(t *testing.T) {
	want := systemInfoFixture()
	payload, err := json.Marshal(want)
	if err != nil {
		t.Fatalf("marshal fixture: %v", err)
	}

	cache := &fakeSystemInfoCache{value: payload}
	store := &fakeSystemInfoStore{err: errors.New("database should not be called")}
	repo := &systemInfoRepo{cache: cache, store: store}

	got, err := repo.Get(context.Background())
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Get() = %+v, want %+v", got, want)
	}
	if store.calls != 0 {
		t.Fatalf("database calls = %d, want 0", store.calls)
	}
}

func TestSystemInfoRepositoryLoadsDatabaseAndCachesAllFields(t *testing.T) {
	want := systemInfoFixture()
	cache := &fakeSystemInfoCache{getErr: redis.Nil}
	store := &fakeSystemInfoStore{info: want}
	repo := &systemInfoRepo{cache: cache, store: store}

	got, err := repo.Get(context.Background())
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Get() = %+v, want %+v", got, want)
	}
	if store.calls != 1 {
		t.Fatalf("database calls = %d, want 1", store.calls)
	}
	if cache.setKey != SystemInfoCacheKey {
		t.Fatalf("cache key = %q, want %q", cache.setKey, SystemInfoCacheKey)
	}

	var cached model.SystemInfo
	if err := json.Unmarshal(cache.setValue, &cached); err != nil {
		t.Fatalf("decode cached system info: %v", err)
	}
	if !reflect.DeepEqual(&cached, want) {
		t.Fatalf("cached info = %+v, want all fields %+v", cached, want)
	}
}

func TestSystemInfoRepositoryFallsBackOnInvalidCache(t *testing.T) {
	want := systemInfoFixture()
	cache := &fakeSystemInfoCache{value: []byte(`{"id":0}`)}
	store := &fakeSystemInfoStore{info: want}
	repo := &systemInfoRepo{cache: cache, store: store}

	got, err := repo.Get(context.Background())
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) || store.calls != 1 {
		t.Fatalf("Get() = %+v, database calls = %d; want database fallback %+v", got, store.calls, want)
	}
}

func systemInfoFixture() *model.SystemInfo {
	return &model.SystemInfo{
		ID:                      1,
		SystemName:              "go-gin-boilerplate",
		SystemVersion:           1710000000001,
		TokenVersion:            1710000000002,
		GlobalDictionaryVersion: 1710000000003,
		RolePermissionVersion:   1710000000004,
		CreatedAt:               time.Unix(100, 0).UTC(),
		UpdatedAt:               time.Unix(200, 0).UTC(),
	}
}
