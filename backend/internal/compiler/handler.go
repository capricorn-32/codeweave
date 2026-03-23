package compiler

import (
	"net/http"

	apperrors "github.com/codeweave/backend/pkg/errors"
	"github.com/gin-gonic/gin"
)

// Handler handles code compilation endpoints.
type Handler struct {
	service Service
}

// NewHandler creates a new compile handler.
func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

// CompileCpp compiles C++ code.
func (h *Handler) CompileCpp(c *gin.Context) {
	var req CompileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := h.service.CompileCpp(c.Request.Context(), &req)
	if err != nil {
		appErr := apperrors.GetAppError(err)
		c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusOK, result)
}

// CompilePython compiles Python code.
func (h *Handler) CompilePython(c *gin.Context) {
	var req CompileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := h.service.CompilePython(c.Request.Context(), &req)
	if err != nil {
		appErr := apperrors.GetAppError(err)
		c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusOK, result)
}
