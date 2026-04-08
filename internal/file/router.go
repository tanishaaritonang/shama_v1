package file

import (
	"github.com/JordanMarcelino/go-gin-starter/internal/file/handler"
	"github.com/JordanMarcelino/go-gin-starter/internal/file/repository"
	"github.com/JordanMarcelino/go-gin-starter/internal/file/service"
	"github.com/JordanMarcelino/go-gin-starter/internal/middleware"
	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
)

func RegisterRoutes(db *sqlx.DB, router *gin.Engine, authMiddleware *middleware.AuthMiddleware) {
	// Initialize dependencies
	fileRepo := repository.NewFileRepository(db)
	fileSvc := service.NewFileService(fileRepo, "./uploads")
	fileHandler := handler.NewFileHandler(fileSvc)

	// Protected routes
	fileGroup := router.Group("/api/v1/files")
	fileGroup.Use(authMiddleware.Authorization())
	{
		fileGroup.POST("", fileHandler.UploadFile)
		fileGroup.GET("", fileHandler.ListFiles)
		fileGroup.GET("/:id", fileHandler.GetFileByID)
		fileGroup.GET("/:id/download", fileHandler.DownloadFile)
	}
}
