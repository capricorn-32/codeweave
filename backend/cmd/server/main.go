package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/codeweave/backend/internal/config"
	"github.com/codeweave/backend/internal/handler"
	"github.com/codeweave/backend/internal/infrastructure"
	"github.com/codeweave/backend/internal/middleware"
	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize database
	db, err := infrastructure.NewDatabase(cfg.DSN(), cfg.Database.MaxConns)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Initialize schema
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	if err := db.InitializeSchema(ctx); err != nil {
		cancel()
		log.Fatalf("Failed to initialize schema: %v", err)
	}
	cancel()

	// Initialize repositories
	userRepo := infrastructure.NewUserRepository(db)
	sessionRepo := infrastructure.NewSessionRepository(db)
	fileRepo := infrastructure.NewFileRepository(db)
	collabRepo := infrastructure.NewCollaboratorRepository(db)

	// Initialize token manager
	tokenMgr := infrastructure.NewJWTTokenManager(cfg.JWT.Secret)

	// Initialize services
	userService := infrastructure.NewUserService(userRepo, tokenMgr)
	sessionService := infrastructure.NewSessionService(sessionRepo, collabRepo, userRepo)
	fileService := infrastructure.NewFileService(fileRepo, collabRepo, sessionRepo)
	compileService := infrastructure.NewCompileService(
		cfg.Compiler.CppTimeout,
		cfg.Compiler.PythonTimeout,
	)
	wsHub := infrastructure.NewWebSocketHub()
	go wsHub.Run()

	// Initialize handlers
	authHandler := handler.NewAuthHandler(userService, tokenMgr)
	sessionHandler := handler.NewSessionHandler(sessionService, fileService, wsHub)
	fileHandler := handler.NewFileHandler(fileService)
	compileHandler := handler.NewCompileHandler(compileService)
	wsHandler := handler.NewWebSocketHandler(wsHub, tokenMgr)

	// Setup router
	if !cfg.IsDevelopment() {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.Default()

	// Apply middlewares
	router.Use(middleware.CORSMiddleware())
	router.Use(middleware.LoggingMiddleware())
	router.Use(middleware.ErrorHandlingMiddleware())

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	router.GET("/ws/:session_id", wsHandler.ServeWS)

	// Auth routes (no auth required)
	auth := router.Group("/api/v1/auth")
	{
		auth.POST("/signup", authHandler.Signup)
		auth.POST("/signin", authHandler.Signin)
	}

	// Protected routes
	api := router.Group("/api/v1")
	api.Use(middleware.AuthMiddleware(tokenMgr))
	{
		// User routes
		api.GET("/auth/me", authHandler.GetMe)
		api.PUT("/auth/me", authHandler.UpdateMe)

		// Session routes
		api.POST("/sessions", sessionHandler.CreateSession)
		api.GET("/sessions", sessionHandler.ListSessions)
		api.GET("/sessions/presence", sessionHandler.ListSessionPresence)
		api.GET("/sessions/:id", sessionHandler.GetSession)
		api.GET("/sessions/:id/presence", sessionHandler.GetSessionPresence)
		api.PUT("/sessions/:id", sessionHandler.UpdateSession)
		api.DELETE("/sessions/:id", sessionHandler.DeleteSession)
		api.POST("/sessions/:id/collaborators", sessionHandler.AddCollaborator)
		api.GET("/sessions/:id/collaborators", sessionHandler.GetCollaborators)

		sessionGroup := api.Group("/sessions/:id")
		sessionGroup.Use(middleware.SessionAccessMiddleware(sessionService))
		{
			// File routes
			sessionGroup.POST("/files", fileHandler.CreateFile)
			sessionGroup.GET("/files", fileHandler.ListFiles)
			sessionGroup.GET("/files/:file_id", fileHandler.GetFile)
			sessionGroup.PUT("/files/:file_id", fileHandler.UpdateFile)
			sessionGroup.DELETE("/files/:file_id", fileHandler.DeleteFile)
			sessionGroup.GET("/files/:file_id/versions", fileHandler.GetFileVersions)

			// Compile routes
			sessionGroup.POST("/compile/cpp", compileHandler.CompileCpp)
			sessionGroup.POST("/compile/python", compileHandler.CompilePython)
		}
	}

	// Create server
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  time.Duration(cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.Server.WriteTimeout) * time.Second,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("CodeWeave backend server starting on port %d", cfg.Server.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit

	// Graceful shutdown
	log.Println("Shutting down server...")
	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Printf("Error during server shutdown: %v", err)
	}

	log.Println("Server stopped")
}
