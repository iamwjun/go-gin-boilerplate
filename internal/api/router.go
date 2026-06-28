package api

import (
	"go-gin-boilerplate/config"
	v1 "go-gin-boilerplate/internal/api/v1"
	"go-gin-boilerplate/internal/middleware"
	"go-gin-boilerplate/internal/repository"
	"go-gin-boilerplate/internal/service"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine, cfg *config.Config) {
	userRepo := repository.NewUserRepository()
	systemInfoRepo := repository.NewSystemInfoRepository()
	tokenBlacklistRepo := repository.NewTokenBlacklistRepository()
	permissionCacheRepo := repository.NewPermissionCacheRepository()
	userSvc := service.NewUserService(userRepo, systemInfoRepo, cfg.Security.MockSMSCodeEnabled())
	systemInfoSvc := service.NewSystemInfoService(systemInfoRepo)
	userHandler := v1.NewUserHandler(userSvc, tokenBlacklistRepo)
	systemInfoHandler := v1.NewSystemInfoHandler(systemInfoSvc)

	publicGroup := r.Group("/api/v1")
	{
		publicGroup.POST("/login", userHandler.Login)
	}

	protectedGroup := r.Group("/api/v1")
	protectedGroup.Use(
		middleware.Auth(userRepo, systemInfoRepo, tokenBlacklistRepo),
		middleware.Authorize(userRepo, permissionCacheRepo),
	)
	{
		protectedGroup.POST("/logout", userHandler.Logout)
		protectedGroup.GET("/user/info", userHandler.GetCurrentUser)
		protectedGroup.GET("/user/permissions", userHandler.GetCurrentUserPermissions)
		protectedGroup.PATCH("/system/info", systemInfoHandler.Update)
	}
}
