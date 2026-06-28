package middleware

import (
	"errors"
	"net/http"
	"strings"

	"go-gin-boilerplate/internal/repository"
	"go-gin-boilerplate/pkg/auth"
	"go-gin-boilerplate/pkg/response"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const (
	AuthUserIDKey                = "auth_user_id"
	AuthTokenKey                 = "auth_token"
	AuthTokenExpKey              = "auth_token_exp"
	AuthRolePermissionVersionKey = "auth_role_permission_version"
)

func Auth(
	userRepo repository.UserRepository,
	systemInfoRepo repository.SystemInfoRepository,
	tokenBlacklistRepo repository.TokenBlacklistRepository,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, ok := bearerToken(c)
		if !ok {
			abortUnauthorized(c, "缺少或无效的 Authorization Bearer Token")
			return
		}

		claims, err := auth.ParseToken(token)
		if err != nil {
			abortUnauthorized(c, "登录已过期或无效")
			return
		}

		revoked, err := tokenBlacklistRepo.IsRevoked(c.Request.Context(), token)
		if err != nil {
			abortInternalServerError(c, err)
			return
		}
		if revoked {
			abortUnauthorized(c, "登录已退出")
			return
		}

		user, err := userRepo.GetByID(claims.UserID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				abortUnauthorized(c, "登录已过期或无效")
				return
			}
			c.AbortWithStatusJSON(http.StatusInternalServerError, response.Response{
				Code: http.StatusInternalServerError,
				Msg:  err.Error(),
				Data: nil,
			})
			return
		}
		if user.Status != 1 {
			abortUnauthorized(c, "登录已过期或无效")
			return
		}

		systemInfo, err := systemInfoRepo.Get(c.Request.Context())
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, response.Response{
				Code: http.StatusInternalServerError,
				Msg:  err.Error(),
				Data: nil,
			})
			return
		}
		if systemInfo.TokenVersion != claims.TokenVersion {
			abortUnauthorized(c, "登录已过期或无效")
			return
		}

		c.Set(AuthUserIDKey, claims.UserID)
		c.Set(AuthTokenKey, token)
		c.Set(AuthTokenExpKey, claims.Exp)
		c.Set(AuthRolePermissionVersionKey, systemInfo.RolePermissionVersion)
		c.Next()
	}
}

func GetAuthUserID(c *gin.Context) (uint64, bool) {
	value, exists := c.Get(AuthUserIDKey)
	if !exists {
		return 0, false
	}
	userID, ok := value.(uint64)
	return userID, ok
}

func GetAuthToken(c *gin.Context) (string, bool) {
	value, exists := c.Get(AuthTokenKey)
	if !exists {
		return "", false
	}
	token, ok := value.(string)
	return token, ok
}

func GetAuthTokenExp(c *gin.Context) (int64, bool) {
	value, exists := c.Get(AuthTokenExpKey)
	if !exists {
		return 0, false
	}
	tokenExp, ok := value.(int64)
	return tokenExp, ok
}

func GetAuthRolePermissionVersion(c *gin.Context) (uint64, bool) {
	value, exists := c.Get(AuthRolePermissionVersionKey)
	if !exists {
		return 0, false
	}
	version, ok := value.(uint64)
	return version, ok
}

func bearerToken(c *gin.Context) (string, bool) {
	value := strings.TrimSpace(c.GetHeader("Authorization"))
	if value == "" {
		return "", false
	}

	parts := strings.Fields(value)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || parts[1] == "" {
		return "", false
	}
	return parts[1], true
}

func abortUnauthorized(c *gin.Context, msg string) {
	c.AbortWithStatusJSON(http.StatusUnauthorized, response.Response{
		Code: http.StatusUnauthorized,
		Msg:  msg,
		Data: nil,
	})
}

func abortInternalServerError(c *gin.Context, err error) {
	c.AbortWithStatusJSON(http.StatusInternalServerError, response.Response{
		Code: http.StatusInternalServerError,
		Msg:  err.Error(),
		Data: nil,
	})
}
