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
	value     []byte
	getErr    error
	setErr    error
	setKey    string
	setValue  []byte
	deleteKey string
	deleteErr error
}

func (c *fakeSystemInfoCache) Get(context.Context, string) ([]byte, error) {
	return c.value, c.getErr
}

func (c *fakeSystemInfoCache) Set(_ context.Context, key string, value []byte) error {
	c.setKey = key
	c.setValue = append([]byte(nil), value...)
	return c.setErr
}

func (c *fakeSystemInfoCache) Delete(_ context.Context, key string) error {
	c.deleteKey = key
	return c.deleteErr
}

type fakeSystemInfoStore struct {
	info       *model.SystemInfo
	err        error
	calls      int
	update     model.SystemInfoUpdate
	updateInfo *model.SystemInfo
	updateErr  error
}

func (s *fakeSystemInfoStore) GetByID(uint8) (*model.SystemInfo, error) {
	s.calls++
	return s.info, s.err
}

func (s *fakeSystemInfoStore) Update(
	_ context.Context,
	_ uint8,
	update model.SystemInfoUpdate,
) (*model.SystemInfo, error) {
	s.update = update
	if s.updateErr != nil {
		return nil, s.updateErr
	}
	return s.updateInfo, nil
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

func TestSystemInfoRepositoryUpdateSynchronizesCache(t *testing.T) {
	name := "updated-system"
	version := uint64(1710000000100)
	update := model.SystemInfoUpdate{
		SystemName:    &name,
		SystemVersion: &version,
	}
	updated := systemInfoFixture()
	updated.SystemName = name
	updated.SystemVersion = version

	cache := &fakeSystemInfoCache{}
	store := &fakeSystemInfoStore{updateInfo: updated}
	repo := &systemInfoRepo{cache: cache, store: store}

	got, err := repo.Update(context.Background(), update)
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if !reflect.DeepEqual(got, updated) {
		t.Fatalf("Update() = %+v, want %+v", got, updated)
	}
	if store.update.SystemName == nil || *store.update.SystemName != name {
		t.Fatalf("database update = %+v, want system name %q", store.update, name)
	}
	if cache.setKey != SystemInfoCacheKey {
		t.Fatalf("cache key = %q, want %q", cache.setKey, SystemInfoCacheKey)
	}

	var cached model.SystemInfo
	if err := json.Unmarshal(cache.setValue, &cached); err != nil {
		t.Fatalf("decode cached system info: %v", err)
	}
	if !reflect.DeepEqual(&cached, updated) {
		t.Fatalf("cached info = %+v, want %+v", cached, updated)
	}
}

func TestSystemInfoRepositoryUpdateRequiresSuccessfulCacheSync(t *testing.T) {
	cacheErr := errors.New("redis unavailable")
	cache := &fakeSystemInfoCache{setErr: cacheErr}
	repo := &systemInfoRepo{
		cache: cache,
		store: &fakeSystemInfoStore{updateInfo: systemInfoFixture()},
	}

	_, err := repo.Update(context.Background(), model.SystemInfoUpdate{
		TokenVersion: uint64Pointer(1710000000100),
	})
	if !errors.Is(err, cacheErr) {
		t.Fatalf("Update() error = %v, want %v", err, cacheErr)
	}
	if cache.deleteKey != SystemInfoCacheKey {
		t.Fatalf("deleted cache key = %q, want %q", cache.deleteKey, SystemInfoCacheKey)
	}
}

func TestSystemInfoVersionsMustIncrease(t *testing.T) {
	current := systemInfoFixture()
	higher := current.TokenVersion + 1
	equal := current.TokenVersion
	lower := current.TokenVersion - 1
	name := "updated-system"

	tests := []struct {
		name   string
		update model.SystemInfoUpdate
		want   bool
	}{
		{
			name:   "name only",
			update: model.SystemInfoUpdate{SystemName: &name},
			want:   true,
		},
		{
			name:   "higher version",
			update: model.SystemInfoUpdate{TokenVersion: &higher},
			want:   true,
		},
		{
			name:   "equal version",
			update: model.SystemInfoUpdate{TokenVersion: &equal},
			want:   false,
		},
		{
			name:   "lower version",
			update: model.SystemInfoUpdate{TokenVersion: &lower},
			want:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := versionsIncrease(current, tt.update); got != tt.want {
				t.Fatalf("versionsIncrease() = %t, want %t", got, tt.want)
			}
		})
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

func uint64Pointer(value uint64) *uint64 {
	return &value
}
