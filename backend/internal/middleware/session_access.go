package middleware

import (
	"fmt"
	"net/http"

	"github.com/codeweave/backend/internal/session"
	apperrors "github.com/codeweave/backend/pkg/errors"
	"github.com/gin-gonic/gin"
)

func SessionAccessMiddleware(sessionService session.Service) gin.HandlerFunc {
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

		sess, err := sessionService.GetSession(c.Request.Context(), sessionID)
		if err != nil {
			appErr := apperrors.GetAppError(err)
			c.JSON(appErr.Code, gin.H{"error": appErr.Message})
			c.Abort()
			return
		}

		fmt.Println(sess.OwnerID, userID)

		if sess.OwnerID == userID || sess.IsPublic {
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
