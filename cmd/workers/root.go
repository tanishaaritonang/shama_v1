package workers

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/JordanMarcelino/go-gin-starter/internal/auth"
	"github.com/JordanMarcelino/go-gin-starter/internal/chat"
	"github.com/JordanMarcelino/go-gin-starter/internal/config"
	"github.com/JordanMarcelino/go-gin-starter/internal/database"
	"github.com/JordanMarcelino/go-gin-starter/internal/file"
	"github.com/JordanMarcelino/go-gin-starter/internal/middleware"
	"github.com/JordanMarcelino/go-gin-starter/internal/pkg/logger"
	"github.com/JordanMarcelino/go-gin-starter/internal/pkg/utils/jwtutils"
	"github.com/JordanMarcelino/go-gin-starter/internal/server"
	"github.com/JordanMarcelino/go-gin-starter/internal/task"
	"github.com/JordanMarcelino/go-gin-starter/internal/workflow"
	"github.com/gin-gonic/gin"
	"github.com/spf13/cobra"
)

func Start() {
	cfg := config.InitConfig()
	logger.SetZerologLogger(cfg)
	
	// Initialize database
	db := database.InitPostgres(cfg)
	defer db.Close()

	// Initialize global dependencies
	jwtUtil := jwtutils.NewJwtUtil(cfg.Jwt)
	authMiddleware := middleware.NewAuthMiddleware(jwtUtil)

	// Create Gin engine
	gin.SetMode(cfg.App.Environment)
	router := gin.New()
	router.ContextWithFallback = true
	router.HandleMethodNotAllowed = true

	// Register middleware
	server.RegisterMiddleware(router, cfg)
	server.RegisterValidators()

	// Register module routes
	auth.RegisterRoutes(cfg, db, router, authMiddleware)
	task.RegisterRoutes(db, router, authMiddleware)
	workflow.RegisterRoutes(db, router, authMiddleware)
	chat.RegisterRoutes(db, router, authMiddleware)
	file.RegisterRoutes(db, router, authMiddleware)

	// Register app controller (health, 404, etc)
	router.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{"message": "status UP"})
	})
	router.NoRoute(func(ctx *gin.Context) {
		ctx.JSON(404, gin.H{"message": "route not found"})
	})
	router.NoMethod(func(ctx *gin.Context) {
		ctx.JSON(405, gin.H{"message": "method not allowed"})
	})

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	rootCmd := &cobra.Command{}
	cmd := []*cobra.Command{
		{
			Use:   "serve-all",
			Short: "Run all",
			Run: func(cmd *cobra.Command, _ []string) {
				runHttpWorkerWithRouter(cfg, ctx, router)
			},
		},
	}

	rootCmd.AddCommand(cmd...)
	if err := rootCmd.Execute(); err != nil {
		log.Fatal(err)
	}
}

func runHttpWorkerWithRouter(cfg *config.Config, ctx context.Context, router *gin.Engine) {
	srv := server.NewHttpServer(cfg)
	srv.SetHandler(router)
	go srv.Start()

	<-ctx.Done()
	srv.Shutdown()
}
