package main

import (
	"log"
	"net/http"
	_ "net/http/pprof"
	"time"

	"github.com/codeweave/backend/internal/auth"
	"github.com/codeweave/backend/internal/compiler"
	"github.com/codeweave/backend/internal/config"
	"github.com/codeweave/backend/internal/contest"
	"github.com/codeweave/backend/internal/file"
	"github.com/codeweave/backend/internal/middleware"
	"github.com/codeweave/backend/internal/session"
	"github.com/codeweave/backend/internal/user"
	"github.com/codeweave/backend/internal/websocket"
	"github.com/gin-gonic/gin"
)

func buildRouter(
	cfg *config.Config,
	tokenMgr auth.TokenManager,
	sessionService session.Service,
	userHandler *user.Handler,
	sessionHandler *session.Handler,
	fileHandler *file.FileHandler,
	compileHandler *compiler.Handler,
	contestHandler *contest.Handler,
	wsHandler *websocket.Handler,
	compileService compiler.Service,
) *gin.Engine {
	if !cfg.IsDevelopment() {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.Default()

	router.Use(middleware.CORSMiddleware())
	router.Use(middleware.LoggingMiddleware())
	router.Use(middleware.ErrorHandlingMiddleware())

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":    "ok",
			"timestamp": time.Now().Unix(),
		})
	})

	// Metrics endpoint
	router.GET("/metrics", func(c *gin.Context) {
		metrics := compileService.GetMetrics()
		c.JSON(http.StatusOK, metrics)
	})

	// Initialize pprof profiling on port 6060
	go func() {
		log.Println("Profiling server starting on :6060")
		if err := http.ListenAndServe(":6060", nil); err != nil && err != http.ErrServerClosed {
			log.Printf("pprof server error: %v", err)
		}
	}()

	router.GET("/ws/:session_id", wsHandler.ServeWS)

	authGroup := router.Group("/api/v1/auth")
	{
		authGroup.POST("/signup", userHandler.Signup)
		authGroup.POST("/signin", userHandler.Signin)
	}

	api := router.Group("/api/v1")
	api.Use(middleware.AuthMiddleware(tokenMgr))
	{
		api.GET("/auth/me", userHandler.GetMe)
		api.PUT("/auth/me", userHandler.UpdateMe)

		api.POST("/contests", contestHandler.CreateContest)
		api.PUT("/contests/:id", contestHandler.UpdateContest)
		api.DELETE("/contests/:id", contestHandler.DeleteContest)
		api.GET("/contests/upcoming", contestHandler.ListUpcoming)
		api.GET("/contests/ongoing", contestHandler.ListOngoing)
		api.GET("/contests/mine", contestHandler.ListMine)
		api.GET("/contests/:id", contestHandler.GetContest)
		api.GET("/contests/:id/problems", contestHandler.ListProblems)
		api.GET("/contests/:id/problems/:problem_id", contestHandler.GetProblem)
		api.POST("/contests/:id/problems", contestHandler.CreateProblem)
		api.DELETE("/contests/:id/problems/:problem_id", contestHandler.DeleteProblem)
		api.POST("/contests/:id/problems/:problem_id/run-sample", contestHandler.RunSample)
		api.POST("/contests/:id/problems/:problem_id/submit", contestHandler.SubmitProblem)
		api.GET("/contests/:id/problems/:problem_id/submissions", contestHandler.ListMySubmissions)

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
			sessionGroup.POST("/files", fileHandler.CreateFile)
			sessionGroup.GET("/files", fileHandler.ListFiles)
			sessionGroup.GET("/files/:file_id", fileHandler.GetFile)
			sessionGroup.PUT("/files/:file_id", fileHandler.UpdateFile)
			sessionGroup.DELETE("/files/:file_id", fileHandler.DeleteFile)
			sessionGroup.GET("/files/:file_id/versions", fileHandler.GetFileVersions)

			sessionGroup.POST("/compile/cpp", compileHandler.CompileCpp)
			sessionGroup.POST("/compile/python", compileHandler.CompilePython)
		}
	}

	return router
}
