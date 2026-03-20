package middleware

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/codeweave/backend/internal/domain"
	"github.com/codeweave/backend/internal/infrastructure"
	apperrors "github.com/codeweave/backend/pkg/errors"
	"github.com/gin-gonic/gin"
)

func AuthMiddleware(tokenMgr domain.TokenManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing authorization header"})
			c.Abort()
			return
		}

		const bearer = "Bearer "
		if !strings.HasPrefix(authHeader, bearer) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization header format"})
			c.Abort()
			return
		}

		token := strings.TrimPrefix(authHeader, bearer)
		userID, err := tokenMgr.ValidateToken(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			c.Abort()
			return
		}

		c.Set("user_id", userID)
		c.Next()
	}
}

func ErrorHandlingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if len(c.Errors) == 0 {
			return
		}

		err := c.Errors.Last().Err
		if appErr, ok := err.(*apperrors.AppError); ok {
			c.JSON(appErr.Code, gin.H{"error": appErr.Message, "type": appErr.Type})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error", "type": "internal_error"})
	}
}

func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE, PATCH")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func LoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
	}
}

func SessionAccessMiddleware(sessionService *infrastructure.SessionService) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetString("user_id")
		if userID == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			c.Abort()
			return
		}

		sessionID := c.Param("id")
		if sessionID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "session ID is required"})
			c.Abort()
			return
		}

		session, err := sessionService.GetSession(c.Request.Context(), sessionID)
		if err != nil {
			appErr := apperrors.GetAppError(err)
			c.JSON(appErr.Code, gin.H{"error": appErr.Message})
			c.Abort()
			return
		}

		fmt.Println(session.OwnerID, userID)

		if session.OwnerID == userID || session.IsPublic {
			c.Next()
			return
		}

		if _, err := sessionService.GetCollaborator(c.Request.Context(), sessionID, userID); err != nil {
			if appErr := apperrors.GetAppError(err); appErr.Code == http.StatusNotFound {
				c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
				c.Abort()
				return
			}

			appErr := apperrors.GetAppError(err)
			c.JSON(appErr.Code, gin.H{"error": appErr.Message})
			c.Abort()
			return
		}

		c.Next()
	}
}
