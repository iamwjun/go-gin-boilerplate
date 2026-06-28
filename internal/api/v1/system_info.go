package v1

import (
	"errors"

	"go-gin-boilerplate/internal/model"
	"go-gin-boilerplate/internal/service"
	"go-gin-boilerplate/pkg/response"

	"github.com/gin-gonic/gin"
)

type SystemInfoHandler struct {
	svc service.SystemInfoService
}

func NewSystemInfoHandler(svc service.SystemInfoService) *SystemInfoHandler {
	return &SystemInfoHandler{svc: svc}
}

func (h *SystemInfoHandler) Update(c *gin.Context) {
	var req model.SystemInfoUpdate
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "请求参数错误")
		return
	}

	info, err := h.svc.Update(c.Request.Context(), req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrNoSystemInfoFields):
			response.Error(c, 400, "至少提供一个需要更新的字段")
		case errors.Is(err, service.ErrInvalidSystemName):
			response.Error(c, 400, "系统名称不能为空")
		case errors.Is(err, service.ErrInvalidSystemInfoVersion):
			response.Error(c, 400, "版本号必须大于0")
		case errors.Is(err, service.ErrSystemInfoVersionNotIncreased):
			response.Error(c, 400, "版本号必须大于当前值")
		default:
			response.Error(c, 500, "系统信息更新失败")
		}
		return
	}

	response.Success(c, info)
}
