package auth

import (
	"github.com/JordanMarcelino/go-gin-starter/internal/auth/handler"
	"github.com/JordanMarcelino/go-gin-starter/internal/auth/repository"
	"github.com/JordanMarcelino/go-gin-starter/internal/auth/service"
	"github.com/JordanMarcelino/go-gin-starter/internal/config"
	"github.com/JordanMarcelino/go-gin-starter/internal/middleware"
	"github.com/JordanMarcelino/go-gin-starter/internal/pkg/utils/encryptutils"
	"github.com/JordanMarcelino/go-gin-starter/internal/pkg/utils/jwtutils"
	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
)

func RegisterRoutes(cfg *config.Config, db *sqlx.DB, router *gin.Engine, authMiddleware *middleware.AuthMiddleware) {
	// Initialize dependencies
	bcrypt := encryptutils.NewBcryptEncryptor(cfg.App.BCryptCost)
	jwtUtil := jwtutils.NewJwtUtil(cfg.Jwt)
	authRepo := repository.NewAuthRepository(db)
	authSvc := service.NewAuthService(authRepo, bcrypt, jwtUtil)
	authHandler := handler.NewAuthHandler(authSvc)

	// Public routes
	authGroup := router.Group("/api/v1/auth")
	{
		authGroup.POST("/register", authHandler.Register)
		authGroup.POST("/login", authHandler.Login)
	}
}
