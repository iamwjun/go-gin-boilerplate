package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"testing"

	"go-gin-boilerplate/internal/model"

	"github.com/redis/go-redis/v9"
)

type fakePermissionCacheRedisClient struct {
	hash       map[string]string
	hmgetErr   error
	evalErr    error
	evalScript string
	evalKeys   []string
}

func (c *fakePermissionCacheRedisClient) HMGet(
	ctx context.Context,
	_ string,
	fields ...string,
) *redis.SliceCmd {
	values := make([]interface{}, len(fields))
	for index, field := range fields {
		if value, ok := c.hash[field]; ok {
			values[index] = value
		}
	}
	cmd := redis.NewSliceCmd(ctx)
	cmd.SetVal(values)
	cmd.SetErr(c.hmgetErr)
	return cmd
}

func (c *fakePermissionCacheRedisClient) Eval(
	ctx context.Context,
	script string,
	keys []string,
	args ...interface{},
) *redis.Cmd {
	c.evalScript = script
	c.evalKeys = append([]string(nil), keys...)
	cmd := redis.NewCmd(ctx)
	if c.evalErr != nil {
		cmd.SetErr(c.evalErr)
		return cmd
	}

	if len(args) > 0 {
		incoming, _ := strconv.ParseUint(fmt.Sprint(args[0]), 10, 64)
		current, _ := strconv.ParseUint(c.hash[permissionVersionField], 10, 64)
		if current > incoming {
			cmd.SetVal(int64(0))
			return cmd
		}
	}

	c.hash = make(map[string]string)
	if len(args) > 0 {
		c.hash[permissionVersionField] = fmt.Sprint(args[0])
	}
	for index := 1; index+1 < len(args); index += 2 {
		field := fmt.Sprint(args[index])
		switch value := args[index+1].(type) {
		case []byte:
			c.hash[field] = string(value)
		default:
			c.hash[field] = fmt.Sprint(value)
		}
	}
	cmd.SetVal(int64(1))
	return cmd
}

func TestPermissionSnapshotAllowsUserRoute(t *testing.T) {
	snapshot := NewPermissionSnapshot(9, []model.UserAPIPermission{
		{
			UserID:       12,
			RoleID:       2,
			PermissionID: 5,
			HTTPMethod:   " get ",
			Path:         " /api/v1/users/:id ",
		},
	})

	if !snapshot.Allows(12, http.MethodGet, "/api/v1/users/:id") {
		t.Fatal("Allows() = false, want true")
	}
	if snapshot.Allows(13, http.MethodGet, "/api/v1/users/:id") {
		t.Fatal("Allows() = true for another user, want false")
	}
}

func TestPermissionCacheRepositorySetAndGet(t *testing.T) {
	snapshot := NewPermissionSnapshot(9, []model.UserAPIPermission{
		{
			UserID:       12,
			RoleID:       2,
			PermissionID: 5,
			HTTPMethod:   http.MethodGet,
			Path:         "/api/v1/user/info",
		},
	})
	client := &fakePermissionCacheRedisClient{}
	repo := &redisPermissionCacheRepository{client: client}

	if err := repo.Set(context.Background(), snapshot); err != nil {
		t.Fatalf("Set() error = %v", err)
	}
	if len(client.evalKeys) != 1 || client.evalKeys[0] != PermissionCacheKey {
		t.Fatalf("redis keys = %v, want %q", client.evalKeys, PermissionCacheKey)
	}
	if client.evalScript != replacePermissionCacheScript {
		t.Fatal("Set() did not use atomic replacement script")
	}

	got, found, err := repo.Get(context.Background(), 12)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if !found || got.RolePermissionVersion != 9 {
		t.Fatalf("Get() = found %t snapshot %+v, want version 9", found, got)
	}
	if !got.Allows(12, http.MethodGet, "/api/v1/user/info") {
		t.Fatal("cached snapshot does not allow expected route")
	}
}

func TestPermissionCacheRepositoryReturnsValidEmptyUserPermissions(t *testing.T) {
	repo := &redisPermissionCacheRepository{
		client: &fakePermissionCacheRedisClient{
			hash: map[string]string{permissionVersionField: "9"},
		},
	}

	snapshot, found, err := repo.Get(context.Background(), 12)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if !found || snapshot.Allows(12, http.MethodGet, "/api/v1/user/info") {
		t.Fatalf("Get() = found %t snapshot %+v, want valid empty permissions", found, snapshot)
	}
}

func TestPermissionCacheRepositoryTreatsMissingOrInvalidValueAsMiss(t *testing.T) {
	tests := []struct {
		name string
		hash map[string]string
	}{
		{name: "missing", hash: nil},
		{name: "invalid version", hash: map[string]string{permissionVersionField: "bad"}},
		{
			name: "invalid user json",
			hash: map[string]string{
				permissionVersionField:  "9",
				permissionUserField(12): `{`,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &redisPermissionCacheRepository{
				client: &fakePermissionCacheRedisClient{hash: tt.hash},
			}
			snapshot, found, err := repo.Get(context.Background(), 12)
			if err != nil {
				t.Fatalf("Get() error = %v", err)
			}
			if found || snapshot != nil {
				t.Fatalf("Get() = found %t snapshot %+v, want cache miss", found, snapshot)
			}
		})
	}
}

func TestPermissionCacheRepositoryReturnsRedisError(t *testing.T) {
	wantErr := errors.New("redis unavailable")
	repo := &redisPermissionCacheRepository{
		client: &fakePermissionCacheRedisClient{hmgetErr: wantErr},
	}

	_, _, err := repo.Get(context.Background(), 12)
	if !errors.Is(err, wantErr) {
		t.Fatalf("Get() error = %v, want %v", err, wantErr)
	}
}

func TestPermissionCacheRepositoryDoesNotOverwriteNewerVersion(t *testing.T) {
	client := &fakePermissionCacheRedisClient{
		hash: map[string]string{
			permissionVersionField:  "10",
			permissionUserField(12): `[{"http_method":"GET","path":"/new"}]`,
		},
	}
	repo := &redisPermissionCacheRepository{client: client}

	if err := repo.Set(context.Background(), NewPermissionSnapshot(9, nil)); err != nil {
		t.Fatalf("Set() error = %v", err)
	}
	if client.hash[permissionVersionField] != "10" {
		t.Fatalf("cached version = %q, want newer version 10", client.hash[permissionVersionField])
	}
}

func TestPermissionSnapshotJSONContainsVersionAndUsers(t *testing.T) {
	snapshot := NewPermissionSnapshot(9, nil)
	payload, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	if string(payload) != `{"role_permission_version":9,"users":{}}` {
		t.Fatalf("snapshot JSON = %s", payload)
	}
}
