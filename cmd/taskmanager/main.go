package main

import (
	"task-manager/internal/config"
	"task-manager/internal/middleware"
	"task-manager/internal/models"
	"task-manager/internal/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	config.ConnectDB()

	config.DB.AutoMigrate(
		&models.User{},
		&models.Task{},
	)

	r.Use(middleware.Logger())

	routes.SetupRoutes(r)

	r.Run(":8080")
}
