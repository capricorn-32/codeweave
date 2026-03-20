package handler

import (
	"fmt"
	"net/http"
	"time"

	"github.com/codeweave/backend/internal/domain"
	"github.com/codeweave/backend/internal/infrastructure"
	apperrors "github.com/codeweave/backend/pkg/errors"
	"github.com/gin-gonic/gin"
)

type SessionHandler struct {
	sessionService domain.SessionService
	fileService    domain.FileService
	wsHub          *infrastructure.WebSocketHub
}

func NewSessionHandler(sessionService domain.SessionService, fileService domain.FileService, wsHub *infrastructure.WebSocketHub) *SessionHandler {
	return &SessionHandler{sessionService: sessionService, fileService: fileService, wsHub: wsHub}
}

type CreateSessionRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	IsPublic    *bool  `json:"is_public"`
}

type AddCollaboratorRequest struct {
	UserID string `json:"user_id" binding:"required"`
	Role   string `json:"role" binding:"required"`
}

type CollaboratorResponse struct {
	ID        string `json:"id"`
	UserID    string `json:"user_id"`
	Username  string `json:"username"`
	Email     string `json:"email"`
	AvatarURL string `json:"avatar_url,omitempty"`
	Role      string `json:"role"`
	JoinedAt  string `json:"joined_at"`
}

type PresenceResponse struct {
	ConnectedCount int                           `json:"connected_count"`
	Users          []infrastructure.PresenceUser `json:"users"`
}

func (h *SessionHandler) CreateSession(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req CreateSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	isPublic := true
	if req.IsPublic != nil {
		isPublic = *req.IsPublic
	}

	session, err := h.sessionService.CreateSession(c.Request.Context(), userID, req.Name, req.Description, isPublic)
	if err != nil {
		appErr := apperrors.GetAppError(err)
		c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		return
	}

	// TODO: This is a temporary solution to create a default file for the session.
	//  	 We should allow users to create files themselves in the future.
	_, err = h.fileService.CreateFile(c.Request.Context(), session.ID, "main.cpp", "cpp")
	if err != nil {
		appErr := apperrors.GetAppError(err)
		c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusCreated, session)
}

func (h *SessionHandler) ListSessions(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	sessions, err := h.sessionService.ListSessions(c.Request.Context(), userID, 20, 0)
	if err != nil {
		appErr := apperrors.GetAppError(err)
		c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusOK, sessions)
}

func (h *SessionHandler) GetSession(c *gin.Context) {
	sessionID := c.Param("id")
	if sessionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "session ID is required"})
		return
	}

	session, err := h.sessionService.GetSession(c.Request.Context(), sessionID)
	if err != nil {
		appErr := apperrors.GetAppError(err)
		c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		return
	}

	userID := c.GetString("user_id")

	fmt.Println(session.ID, userID)

	if session.OwnerID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}

	// Check if the session is public or the user is a collaborator

	c.JSON(http.StatusOK, session)
}

func (h *SessionHandler) UpdateSession(c *gin.Context) {
	sessionID := c.Param("id")
	if sessionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "session ID is required"})
		return
	}

	var req CreateSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	session, err := h.sessionService.GetSession(c.Request.Context(), sessionID)
	if err != nil {
		appErr := apperrors.GetAppError(err)
		c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		return
	}

	session.Name = req.Name
	session.Description = req.Description

	if err := h.sessionService.UpdateSession(c.Request.Context(), session); err != nil {
		appErr := apperrors.GetAppError(err)
		c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusOK, session)
}

func (h *SessionHandler) DeleteSession(c *gin.Context) {
	sessionID := c.Param("id")
	if sessionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "session ID is required"})
		return
	}

	if err := h.sessionService.DeleteSession(c.Request.Context(), sessionID); err != nil {
		appErr := apperrors.GetAppError(err)
		c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *SessionHandler) AddCollaborator(c *gin.Context) {
	sessionID := c.Param("id")
	if sessionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "session ID is required"})
		return
	}

	var req AddCollaboratorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.sessionService.AddCollaborator(c.Request.Context(), sessionID, req.UserID, req.Role); err != nil {
		appErr := apperrors.GetAppError(err)
		c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "collaborator added"})
}

func (h *SessionHandler) GetCollaborators(c *gin.Context) {
	sessionID := c.Param("id")
	if sessionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "session ID is required"})
		return
	}

	collaborators, err := h.sessionService.GetCollaborators(c.Request.Context(), sessionID)
	if err != nil {
		appErr := apperrors.GetAppError(err)
		c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		return
	}

	// Convert to response format with user details
	responses := make([]CollaboratorResponse, 0, len(collaborators))
	for _, collab := range collaborators {
		user, err := h.sessionService.GetUserByID(c.Request.Context(), collab.UserID)
		if err != nil {
			// Skip this collaborator if user not found
			continue
		}
		responses = append(responses, CollaboratorResponse{
			ID:        collab.ID,
			UserID:    collab.UserID,
			Username:  user.Username,
			Email:     user.Email,
			AvatarURL: user.AvatarURL,
			Role:      collab.Role,
			JoinedAt:  collab.JoinedAt.Format(time.RFC3339),
		})
	}

	c.JSON(http.StatusOK, responses)
}

func (h *SessionHandler) ListSessionPresence(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	sessions, err := h.sessionService.ListSessions(c.Request.Context(), userID, 100, 0)
	if err != nil {
		appErr := apperrors.GetAppError(err)
		c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		return
	}

	snapshot := h.wsHub.PresenceSnapshot()
	response := make(map[string]PresenceResponse, len(sessions))
	for _, session := range sessions {
		users := snapshot[session.ID]
		if users == nil {
			users = []infrastructure.PresenceUser{}
		}

		response[session.ID] = PresenceResponse{
			ConnectedCount: len(users),
			Users:          users,
		}
	}

	c.JSON(http.StatusOK, response)
}

func (h *SessionHandler) GetSessionPresence(c *gin.Context) {
	sessionID := c.Param("id")
	if sessionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "session ID is required"})
		return
	}

	users := h.wsHub.SessionPresence(sessionID)
	c.JSON(http.StatusOK, PresenceResponse{
		ConnectedCount: len(users),
		Users:          users,
	})
}
