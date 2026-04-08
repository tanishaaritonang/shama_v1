package task

import (
	"github.com/JordanMarcelino/go-gin-starter/internal/middleware"
	"github.com/JordanMarcelino/go-gin-starter/internal/task/handler"
	"github.com/JordanMarcelino/go-gin-starter/internal/task/repository"
	"github.com/JordanMarcelino/go-gin-starter/internal/task/service"
	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
)

func RegisterRoutes(db *sqlx.DB, router *gin.Engine, authMiddleware *middleware.AuthMiddleware) {
	// Initialize dependencies
	taskRepo := repository.NewTaskRepository(db)
	taskSvc := service.NewTaskService(taskRepo)
	taskHandler := handler.NewTaskHandler(taskSvc)

	// Protected routes
	taskGroup := router.Group("/api/v1/tasks")
	taskGroup.Use(authMiddleware.Authorization())
	{
		taskGroup.POST("", taskHandler.CreateTask)
		taskGroup.GET("", taskHandler.ListTasks)
		taskGroup.GET("/:id", taskHandler.GetTaskByID)
		taskGroup.PATCH("/:id", taskHandler.UpdateTask)
	}
}
