package middleware

import (
	"net/http"

	apperrors "github.com/codeweave/backend/pkg/errors"
	"github.com/gin-gonic/gin"
)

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
