package api

import (
	"go-gin-boilerplate/internal/api/v1"
	"go-gin-boilerplate/internal/repository"
	"go-gin-boilerplate/internal/service"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine) {
	userRepo := repository.NewUserRepository()
	userSvc := service.NewUserService(userRepo)
	userHandler := v1.NewUserHandler(userSvc)

	apiV1 := r.Group("/api/v1")
	{
		apiV1.GET("/users/:id", userHandler.GetUser)
	}
}
