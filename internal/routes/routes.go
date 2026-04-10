package routes

import (
	handler "task-manager/internal/handlers"
	"task-manager/internal/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	println("Routes loaded...")

	r.POST("/signup", handler.Signup)
	r.POST("/login", handler.Login)

	// protected routes

	authRoutes := r.Group("/")
	authRoutes.Use(middleware.AuthMiddleware())

	authRoutes.GET("/tasks", handler.GetTasks)
	authRoutes.POST("/tasks", handler.CreateTask)
	authRoutes.PUT("/tasks/:id", handler.UpdateTask)
	authRoutes.DELETE("/tasks/:id", handler.DeleteTask)
}
