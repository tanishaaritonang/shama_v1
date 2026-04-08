package chat

import (
	"github.com/JordanMarcelino/go-gin-starter/internal/chat/handler"
	"github.com/JordanMarcelino/go-gin-starter/internal/chat/repository"
	"github.com/JordanMarcelino/go-gin-starter/internal/chat/service"
	"github.com/JordanMarcelino/go-gin-starter/internal/middleware"
	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
)

var GlobalHub *service.Hub

func RegisterRoutes(db *sqlx.DB, router *gin.Engine, authMiddleware *middleware.AuthMiddleware) {
	// Initialize dependencies
	GlobalHub = service.NewHub()
	go GlobalHub.Run()

	messageRepo := repository.NewMessageRepository(db)
	chatSvc := service.NewChatService(GlobalHub, messageRepo)
	chatHandler := handler.NewChatHandler(chatSvc)

	// WebSocket route (protected)
	wsGroup := router.Group("/api/v1/ws")
	wsGroup.Use(authMiddleware.Authorization())
	{
		wsGroup.GET("/chat", chatHandler.HandleWebSocket)
	}
}
