package middleware

import (
	"net/http"

	"go-gin-boilerplate/internal/repository"
	"go-gin-boilerplate/pkg/response"

	"github.com/gin-gonic/gin"
)

func Authorize(userRepo repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := GetAuthUserID(c)
		if !ok {
			abortUnauthorized(c, "登录已过期或无效")
			return
		}

		allowed, err := userRepo.HasAPIPermission(
			c.Request.Context(),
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
