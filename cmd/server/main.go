package main

import (
	"log"
	"go-gin-boilerplate/internal/api"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	api.RegisterRoutes(r)

	log.Println("Server is running on :8080...")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Server start failed: %v", err)
	}
}
