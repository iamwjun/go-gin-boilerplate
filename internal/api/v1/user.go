package v1

import (
	"errors"
	"strconv"
	"time"

	"go-gin-boilerplate/internal/middleware"
	"go-gin-boilerplate/internal/repository"
	"go-gin-boilerplate/internal/service"
	"go-gin-boilerplate/pkg/response"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	svc                service.UserService
	tokenBlacklistRepo repository.TokenBlacklistRepository
}

func NewUserHandler(svc service.UserService, tokenBlacklistRepo repository.TokenBlacklistRepository) *UserHandler {
	return &UserHandler{
		svc:                svc,
		tokenBlacklistRepo: tokenBlacklistRepo,
	}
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

func (h *UserHandler) Logout(c *gin.Context) {
	token, ok := middleware.GetAuthToken(c)
	if !ok {
		response.Unauthorized(c, "登录已过期或无效")
		return
	}
	tokenExp, ok := middleware.GetAuthTokenExp(c)
	if !ok {
		response.Unauthorized(c, "登录已过期或无效")
		return
	}
	if h.tokenBlacklistRepo == nil {
		response.Error(c, 500, "退出服务未配置")
		return
	}

	if err := h.tokenBlacklistRepo.Revoke(c.Request.Context(), token, time.Unix(tokenExp, 0)); err != nil {
		response.Error(c, 500, "退出失败，请稍后重试")
		return
	}

	response.Success(c, nil)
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
	userID, ok := middleware.GetAuthUserID(c)
	if !ok {
		response.Unauthorized(c, "登录已过期或无效")
		return
	}
	tokenExp, ok := middleware.GetAuthTokenExp(c)
	if !ok {
		response.Unauthorized(c, "登录已过期或无效")
		return
	}

	user, err := h.svc.GetUserInfo(userID, tokenExp)
	if err != nil {
		response.Error(c, 404, err.Error())
		return
	}

	response.Success(c, user)
}

func (h *UserHandler) GetCurrentUserPermissions(c *gin.Context) {
	userID, ok := middleware.GetAuthUserID(c)
	if !ok {
		response.Unauthorized(c, "登录已过期或无效")
		return
	}

	permissions, err := h.svc.GetPermissions(userID)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}

	response.Success(c, gin.H{
		"permissions": permissions,
	})
}
