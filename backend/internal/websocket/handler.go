package websocket

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"time"

	"github.com/codeweave/backend/internal/auth"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

type Handler struct {
	hub      *Hub
	tokenMgr auth.TokenManager
	upgrader websocket.Upgrader
}

func NewHandler(hub *Hub, tokenMgr auth.TokenManager) *Handler {
	return &Handler{
		hub:      hub,
		tokenMgr: tokenMgr,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin: func(_ *http.Request) bool {
				return true
			},
		},
	}
}

func (h *Handler) ServeWS(c *gin.Context) {
	sessionID := c.Param("session_id")
	if sessionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "session_id is required"})
		return
	}

	token := c.Query("token")
	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing token query parameter"})
		return
	}

	userID, err := h.tokenMgr.ValidateToken(token)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
		return
	}

	username := c.Query("username")
	if username == "" {
		username = userID
	}

	clientID := c.Query("client_id")
	if clientID == "" {
		clientID = generateClientID()
	}

	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}

	client := &Client{
		Hub:       h.hub,
		Conn:      conn,
		Send:      make(chan []byte, 256),
		SessionID: sessionID,
		ClientID:  clientID,
		UserID:    userID,
		Username:  username,
	}

	h.hub.Publish(sessionID, Message{
		Type:      "system",
		SessionID: sessionID,
		ClientID:  clientID,
		UserID:    userID,
		Username:  username,
		Data:      "connected",
		Timestamp: time.Now().UTC(),
	}, nil)

	h.hub.RunClient(client)
}

func generateClientID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "client-fallback"
	}
	return hex.EncodeToString(b)
}
