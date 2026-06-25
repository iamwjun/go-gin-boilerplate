package api

import (
	"go-gin-boilerplate/config"
	"go-gin-boilerplate/internal/api/v1"
	"go-gin-boilerplate/internal/repository"
	"go-gin-boilerplate/internal/service"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine, cfg *config.Config) {
	userRepo := repository.NewUserRepository()
	userSvc := service.NewUserService(userRepo, cfg.Security.MockSMSCodeEnabled())
	userHandler := v1.NewUserHandler(userSvc)

	apiV1 := r.Group("/api/v1")
	{
		apiV1.POST("/login", userHandler.Login)
		apiV1.GET("/users/:id", userHandler.GetUser)
		apiV1.GET("/user/info", userHandler.GetCurrentUser)
		apiV1.GET("/user/permissions", userHandler.GetCurrentUserPermissions)
	}
}
