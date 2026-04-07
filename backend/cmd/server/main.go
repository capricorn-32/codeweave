package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/codeweave/backend/internal/auth"
	"github.com/codeweave/backend/internal/compiler"
	"github.com/codeweave/backend/internal/config"
	"github.com/codeweave/backend/internal/contest"
	"github.com/codeweave/backend/internal/db"
	"github.com/codeweave/backend/internal/file"
	"github.com/codeweave/backend/internal/session"
	"github.com/codeweave/backend/internal/user"
	"github.com/codeweave/backend/internal/websocket"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize database
	database, err := db.NewDatabase(cfg.DSN(), cfg.Database.MaxConns)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.Close()

	// Initialize schema
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	if err := database.InitializeSchema(ctx); err != nil {
		cancel()
		log.Fatalf("Failed to initialize schema: %v", err)
	}
	cancel()

	// Initialize repositories
	userRepo := user.NewRepository(database)
	sessionRepo := session.NewRepository(database)
	contestRepo := contest.NewRepository(database)
	fileRepo := file.NewRepository(database)
	collabRepo := session.NewCollaboratorRepository(database)

	// Initialize token manager
	tokenMgr := auth.NewManager(cfg.JWT.Secret)

	// Initialize services
	userService := user.NewService(userRepo, tokenMgr)
	sessionService := session.NewService(sessionRepo, collabRepo, userRepo)
	contestService := contest.NewService(contestRepo)
	fileService := file.NewService(fileRepo, sessionRepo)
	compileService := compiler.NewService(
		cfg.Compiler.CppTimeout,
		cfg.Compiler.PythonTimeout,
		cfg.Compiler.ContainerMemory,
		cfg.Compiler.ContainerCpus,
		cfg.Compiler.ContainerPidsMax,
		cfg.Compiler.ContainerFsizeMax,
		cfg.Judge.Workers,
		cfg.Judge.QueueBufferSize,
	)
	wsHub := websocket.NewHub()
	go wsHub.Run()

	// Initialize handlers
	authHandler := user.NewHandler(userService, tokenMgr)
	sessionHandler := session.NewHandler(sessionService, fileService, wsHub)
	contestHandler := contest.NewHandler(contestService)
	fileHandler := file.NewHandler(fileService)
	compileHandler := compiler.NewHandler(compileService)
	wsHandler := websocket.NewHandler(wsHub, tokenMgr)

	router := buildRouter(
		cfg,
		tokenMgr,
		sessionService,
		authHandler,
		sessionHandler,
		fileHandler,
		compileHandler,
		contestHandler,
		wsHandler,
		compileService,
	)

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

	// Shutdown compiler service
	log.Println("Shutting down compiler service...")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := compileService.Shutdown(shutdownCtx); err != nil {
		log.Printf("Error during compiler service shutdown: %v", err)
	}

	log.Println("Server stopped")
}
