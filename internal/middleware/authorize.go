package middleware

import (
	"context"
	"errors"
	"net/http"
	"sync"

	"go-gin-boilerplate/internal/repository"
	"go-gin-boilerplate/pkg/response"

	"github.com/gin-gonic/gin"
)

var errRolePermissionVersionMissing = errors.New("auth role permission version missing")

func Authorize(
	userRepo repository.UserRepository,
	permissionCacheRepo repository.PermissionCacheRepository,
) gin.HandlerFunc {
	var rebuildMu sync.Mutex

	return func(c *gin.Context) {
		userID, ok := GetAuthUserID(c)
		if !ok {
			abortUnauthorized(c, "登录已过期或无效")
			return
		}

		rolePermissionVersion, ok := GetAuthRolePermissionVersion(c)
		if !ok || rolePermissionVersion == 0 {
			abortInternalServerError(c, errRolePermissionVersionMissing)
			return
		}

		allowed, err := hasAPIPermission(
			c.Request.Context(),
			userRepo,
			permissionCacheRepo,
			&rebuildMu,
			rolePermissionVersion,
			userID,
			c.Request.Method,
			c.FullPath(),
		)
		if err != nil {
			abortInternalServerError(c, err)
			return
		}
		if !allowed {
			c.AbortWithStatusJSON(http.StatusForbidden, response.Response{
				Code: http.StatusForbidden,
				Msg:  "无接口访问权限",
				Data: nil,
			})
			return
		}

		c.Next()
	}
}

func hasAPIPermission(
	ctx context.Context,
	userRepo repository.UserRepository,
	permissionCacheRepo repository.PermissionCacheRepository,
	rebuildMu *sync.Mutex,
	rolePermissionVersion uint64,
	userID uint64,
	method string,
	path string,
) (bool, error) {
	if permissionCacheRepo == nil {
		return userRepo.HasAPIPermission(ctx, userID, method, path)
	}

	snapshot, found, err := permissionCacheRepo.Get(ctx, userID)
	if err != nil {
		return userRepo.HasAPIPermission(ctx, userID, method, path)
	}
	if found && snapshot.RolePermissionVersion == rolePermissionVersion {
		return snapshot.Allows(userID, method, path), nil
	}

	rebuildMu.Lock()
	defer rebuildMu.Unlock()

	snapshot, found, err = permissionCacheRepo.Get(ctx, userID)
	if err != nil {
		return userRepo.HasAPIPermission(ctx, userID, method, path)
	}
	if found && snapshot.RolePermissionVersion == rolePermissionVersion {
		return snapshot.Allows(userID, method, path), nil
	}

	permissions, err := userRepo.ListUserAPIPermissions(ctx)
	if err != nil {
		return userRepo.HasAPIPermission(ctx, userID, method, path)
	}

	snapshot = repository.NewPermissionSnapshot(rolePermissionVersion, permissions)
	_ = permissionCacheRepo.Set(ctx, snapshot)
	return snapshot.Allows(userID, method, path), nil
}
