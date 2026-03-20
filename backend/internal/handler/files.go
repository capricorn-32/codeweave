package handler

import (
	"fmt"
	"net/http"

	"github.com/codeweave/backend/internal/domain"
	apperrors "github.com/codeweave/backend/pkg/errors"
	"github.com/gin-gonic/gin"
)

// FileHandler handles file endpoints
type FileHandler struct {
	fileService domain.FileService
}

// NewFileHandler creates a new file handler
func NewFileHandler(fileService domain.FileService) *FileHandler {
	return &FileHandler{
		fileService: fileService,
	}
}

// CreateFileRequest represents a create file request
type CreateFileRequest struct {
	Name     string `json:"name" binding:"required"`
	Language string `json:"language" binding:"required,oneof=cpp python"`
}

// CreateFile creates a new file
func (h *FileHandler) CreateFile(c *gin.Context) {
	sessionID := c.Param("id")
	if sessionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "session ID is required"})
		return
	}

	var req CreateFileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	file, err := h.fileService.CreateFile(c.Request.Context(), sessionID, req.Name, req.Language)
	if err != nil {
		appErr := apperrors.GetAppError(err)
		c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusCreated, file)
}

// ListFiles lists files in a session
func (h *FileHandler) ListFiles(c *gin.Context) {
	sessionID := c.Param("id")
	if sessionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "session ID is required"})
		return
	}

	files, err := h.fileService.ListFiles(c.Request.Context(), sessionID)
	if err != nil {
		appErr := apperrors.GetAppError(err)
		c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusOK, files)
}

// GetFile gets a file
func (h *FileHandler) GetFile(c *gin.Context) {
	fileID := c.Param("file_id")
	if fileID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file ID is required"})
		return
	}

	file, err := h.fileService.GetFile(c.Request.Context(), fileID)
	if err != nil {
		appErr := apperrors.GetAppError(err)
		c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusOK, file)
}

// UpdateFileRequest represents an update file request
type UpdateFileRequest struct {
	Name    string `json:"name"`
	Content string `json:"content"`
}

// UpdateFile updates a file
func (h *FileHandler) UpdateFile(c *gin.Context) {
	fileID := c.Param("file_id")
	if fileID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file ID is required"})
		return
	}

	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req UpdateFileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	file, err := h.fileService.GetFile(c.Request.Context(), fileID)
	if err != nil {
		appErr := apperrors.GetAppError(err)
		c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		return
	}

	// Save previous version if content changed
	if req.Content != "" && req.Content != file.Content {
		if err := h.fileService.SaveVersion(c.Request.Context(), fileID, file.Content, userID); err != nil {
			// Log error but don't fail the update
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save version"})
			return
		}
	}

	if req.Name != "" {
		file.Name = req.Name
	}
	if req.Content != "" {
		file.Content = req.Content
	}

	if err := h.fileService.UpdateFile(c.Request.Context(), file); err != nil {
		appErr := apperrors.GetAppError(err)
		c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusOK, file)
}

// DeleteFile deletes a file
func (h *FileHandler) DeleteFile(c *gin.Context) {
	fileID := c.Param("file_id")
	if fileID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file ID is required"})
		return
	}

	if err := h.fileService.DeleteFile(c.Request.Context(), fileID); err != nil {
		appErr := apperrors.GetAppError(err)
		c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

// GetFileVersions gets file versions
func (h *FileHandler) GetFileVersions(c *gin.Context) {
	fileID := c.Param("file_id")
	if fileID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file ID is required"})
		return
	}

	versions, err := h.fileService.GetVersions(c.Request.Context(), fileID)
	if err != nil {
		appErr := apperrors.GetAppError(err)
		c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusOK, versions)
}

// CompileHandler handles code compilation endpoints
type CompileHandler struct {
	compileService domain.CompileService
}

// NewCompileHandler creates a new compile handler
func NewCompileHandler(compileService domain.CompileService) *CompileHandler {
	return &CompileHandler{
		compileService: compileService,
	}
}

// CompileCpp compiles C++ code
func (h *CompileHandler) CompileCpp(c *gin.Context) {
	var req domain.CompileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := h.compileService.CompileCpp(c.Request.Context(), &req)
	if err != nil {
		appErr := apperrors.GetAppError(err)
		c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		return
	}
	fmt.Println(result)
	c.JSON(http.StatusOK, result)
}

// CompilePython compiles Python code
func (h *CompileHandler) CompilePython(c *gin.Context) {
	var req domain.CompileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := h.compileService.CompilePython(c.Request.Context(), &req)
	if err != nil {
		appErr := apperrors.GetAppError(err)
		c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusOK, result)
}
