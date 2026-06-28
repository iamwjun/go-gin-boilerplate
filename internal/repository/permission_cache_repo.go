package repository

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"

	"go-gin-boilerplate/internal/model"
	"go-gin-boilerplate/pkg/database"

	"github.com/redis/go-redis/v9"
)

const PermissionCacheKey = "rbac:permissions"

const (
	permissionVersionField = "role_permission_version"
	permissionUserPrefix   = "user:"
)

const replacePermissionCacheScript = `
local current = tonumber(redis.call("HGET", KEYS[1], "role_permission_version"))
local incoming = tonumber(ARGV[1])
if current and current > incoming then
    return 0
end
redis.call("DEL", KEYS[1])
redis.call("HSET", KEYS[1], "role_permission_version", ARGV[1])
for i = 2, #ARGV, 2 do
    redis.call("HSET", KEYS[1], ARGV[i], ARGV[i + 1])
end
return 1
`

type CachedAPIPermission struct {
	RoleID       uint64 `json:"role_id"`
	PermissionID uint64 `json:"permission_id"`
	HTTPMethod   string `json:"http_method"`
	Path         string `json:"path"`
}

type PermissionSnapshot struct {
	RolePermissionVersion uint64                           `json:"role_permission_version"`
	Users                 map[uint64][]CachedAPIPermission `json:"users"`
}

func NewPermissionSnapshot(
	version uint64,
	permissions []model.UserAPIPermission,
) *PermissionSnapshot {
	snapshot := &PermissionSnapshot{
		RolePermissionVersion: version,
		Users:                 make(map[uint64][]CachedAPIPermission),
	}
	for _, permission := range permissions {
		snapshot.Users[permission.UserID] = append(
			snapshot.Users[permission.UserID],
			CachedAPIPermission{
				RoleID:       permission.RoleID,
				PermissionID: permission.PermissionID,
				HTTPMethod:   strings.ToUpper(strings.TrimSpace(permission.HTTPMethod)),
				Path:         strings.TrimSpace(permission.Path),
			},
		)
	}
	return snapshot
}

func (s *PermissionSnapshot) Allows(userID uint64, method, path string) bool {
	if s == nil {
		return false
	}
	method = strings.ToUpper(strings.TrimSpace(method))
	path = strings.TrimSpace(path)
	for _, permission := range s.Users[userID] {
		if permission.HTTPMethod == method && permission.Path == path {
			return true
		}
	}
	return false
}

type PermissionCacheRepository interface {
	Get(ctx context.Context, userID uint64) (snapshot *PermissionSnapshot, found bool, err error)
	Set(ctx context.Context, snapshot *PermissionSnapshot) error
}

type permissionCacheRedisClient interface {
	HMGet(ctx context.Context, key string, fields ...string) *redis.SliceCmd
	Eval(ctx context.Context, script string, keys []string, args ...interface{}) *redis.Cmd
}

type redisPermissionCacheRepository struct {
	client permissionCacheRedisClient
}

func NewPermissionCacheRepository() PermissionCacheRepository {
	return &redisPermissionCacheRepository{client: database.RDB}
}

func (r *redisPermissionCacheRepository) Get(
	ctx context.Context,
	userID uint64,
) (*PermissionSnapshot, bool, error) {
	values, err := r.client.HMGet(
		ctx,
		PermissionCacheKey,
		permissionVersionField,
		permissionUserField(userID),
	).Result()
	if err != nil {
		return nil, false, err
	}
	if len(values) != 2 || values[0] == nil {
		return nil, false, nil
	}

	versionText, ok := values[0].(string)
	if !ok {
		return nil, false, nil
	}
	version, err := strconv.ParseUint(versionText, 10, 64)
	if err != nil || version == 0 {
		return nil, false, nil
	}

	snapshot := &PermissionSnapshot{
		RolePermissionVersion: version,
		Users:                 make(map[uint64][]CachedAPIPermission),
	}
	if values[1] == nil {
		return snapshot, true, nil
	}

	permissionsJSON, ok := values[1].(string)
	if !ok {
		return nil, false, nil
	}
	var permissions []CachedAPIPermission
	if err := json.Unmarshal([]byte(permissionsJSON), &permissions); err != nil {
		return nil, false, nil
	}
	snapshot.Users[userID] = permissions
	return snapshot, true, nil
}

func (r *redisPermissionCacheRepository) Set(
	ctx context.Context,
	snapshot *PermissionSnapshot,
) error {
	args := make([]interface{}, 0, 1+len(snapshot.Users)*2)
	args = append(args, strconv.FormatUint(snapshot.RolePermissionVersion, 10))
	for userID, permissions := range snapshot.Users {
		payload, err := json.Marshal(permissions)
		if err != nil {
			return err
		}
		args = append(args, permissionUserField(userID), payload)
	}
	return r.client.Eval(
		ctx,
		replacePermissionCacheScript,
		[]string{PermissionCacheKey},
		args...,
	).Err()
}

func permissionUserField(userID uint64) string {
	return permissionUserPrefix + strconv.FormatUint(userID, 10)
}
