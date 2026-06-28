package main

import (
	"log"

	"go-gin-boilerplate/config"
	"go-gin-boilerplate/internal/api"
	"go-gin-boilerplate/internal/middleware"
	"go-gin-boilerplate/pkg/auth"
	"go-gin-boilerplate/pkg/database"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load("config/config.yaml", "config/config.local.yaml")
	if err != nil {
		log.Fatalf("load config failed: %v", err)
	}
	auth.SetSecret(cfg.Security.JWTSecret)
	if err := auth.ValidateSecret(); err != nil {
		log.Fatalf("invalid JWT configuration: %v", err)
	}
	database.InitMySQL(cfg.Database.Source, cfg.Database.MaxIdleConns, cfg.Database.MaxOpenConns)
	database.InitRedis(cfg.Redis.Addr, cfg.Redis.Password, cfg.Redis.DB)

	r := gin.Default()
	r.Use(middleware.SecureHeaders())

	api.RegisterRoutes(r, cfg)

	log.Println("Server is running on :8080...")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Server start failed: %v", err)
	}
}
