package v1

import (
	"strconv"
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
