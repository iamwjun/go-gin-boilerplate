package v1

import (
	"errors"
	"strconv"
	"strings"

	"go-gin-boilerplate/internal/service"
	"go-gin-boilerplate/pkg/response"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	svc service.UserService
}

func NewUserHandler(svc service.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

type loginRequest struct {
	Phone string `json:"phone" binding:"required"`
	Code  string `json:"code" binding:"required"`
}

func (h *UserHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "手机号和验证码不能为空")
		return
	}

	result, err := h.svc.LoginByPhone(req.Phone, req.Code)
	if err != nil {
		if errors.Is(err, service.ErrInvalidLoginCode) {
			response.Error(c, 400, "验证码错误")
			return
		}
		if errors.Is(err, service.ErrSMSVerifierNotConfigured) {
			response.Error(c, 503, "短信验证码服务未配置")
			return
		}
		response.Error(c, 400, err.Error())
		return
	}

	response.Success(c, result)
}

func (h *UserHandler) GetUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		response.Error(c, 400, "参数错误")
		return
	}

	user, err := h.svc.GetUserByID(id)
	if err != nil {
		response.Error(c, 404, err.Error())
		return
	}

	response.Success(c, user)
}

func (h *UserHandler) GetCurrentUser(c *gin.Context) {
	token, ok := bearerToken(c)
	if !ok {
		response.Unauthorized(c, "缺少或无效的 Authorization Bearer Token")
		return
	}

	user, err := h.svc.GetUserInfoByToken(token)
	if err != nil {
		if errors.Is(err, service.ErrUnauthorized) {
			response.Unauthorized(c, "登录已过期或无效")
			return
		}
		response.Error(c, 404, err.Error())
		return
	}

	response.Success(c, user)
}

func (h *UserHandler) GetCurrentUserPermissions(c *gin.Context) {
	token, ok := bearerToken(c)
	if !ok {
		response.Unauthorized(c, "缺少或无效的 Authorization Bearer Token")
		return
	}

	permissions, err := h.svc.GetPermissionsByToken(token)
	if err != nil {
		if errors.Is(err, service.ErrUnauthorized) {
			response.Unauthorized(c, "登录已过期或无效")
			return
		}
		response.Error(c, 400, err.Error())
		return
	}

	response.Success(c, gin.H{
		"permissions": permissions,
	})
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
