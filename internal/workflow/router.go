package workflow

import (
	"github.com/JordanMarcelino/go-gin-starter/internal/middleware"
	"github.com/JordanMarcelino/go-gin-starter/internal/workflow/handler"
	"github.com/JordanMarcelino/go-gin-starter/internal/workflow/repository"
	"github.com/JordanMarcelino/go-gin-starter/internal/workflow/service"
	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
)

func RegisterRoutes(db *sqlx.DB, router *gin.Engine, authMiddleware *middleware.AuthMiddleware) {
	// Initialize dependencies
	workflowRepo := repository.NewWorkflowRepository(db)
	workflowSvc := service.NewWorkflowService(workflowRepo)
	workflowHandler := handler.NewWorkflowHandler(workflowSvc)

	// Protected routes
	workflowGroup := router.Group("/api/v1/workflows")
	workflowGroup.Use(authMiddleware.Authorization())
	{
		workflowGroup.POST("", workflowHandler.CreateWorkflow)
		workflowGroup.GET("", workflowHandler.ListWorkflows)
		workflowGroup.GET("/:id", workflowHandler.GetWorkflowByID)
		workflowGroup.PATCH("/:id/approve", workflowHandler.ApproveWorkflow)
		workflowGroup.PATCH("/:id/reject", workflowHandler.RejectWorkflow)
	}
}
