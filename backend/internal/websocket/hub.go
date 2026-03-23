package websocket

import (
	"encoding/json"
	"log"
	"strings"
	"sync"
	"time"
)

type wsEnvelope struct {
	SessionID string
	Payload   Message
	Sender    *Client
}

type Hub struct {
	clients       map[string]map[*Client]struct{}
	register      chan *Client
	unregister    chan *Client
	broadcast     chan wsEnvelope
	mu            sync.RWMutex
	maxMessageLen int
}

type Client struct {
	Hub       *Hub
	Conn      Conn
	Send      chan []byte
	SessionID string
	ClientID  string
	UserID    string
	Username  string
}

type Conn interface {
	ReadMessage() (messageType int, p []byte, err error)
	WriteMessage(messageType int, data []byte) error
	Close() error
	SetReadDeadline(t time.Time) error
	SetWriteDeadline(t time.Time) error
	SetPongHandler(h func(string) error)
}

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	defaultMaxSize = 1 << 20
)

func NewHub() *Hub {
	return &Hub{
		clients:       make(map[string]map[*Client]struct{}),
		register:      make(chan *Client),
		unregister:    make(chan *Client),
		broadcast:     make(chan wsEnvelope, 128),
		maxMessageLen: defaultMaxSize,
	}
}

func (h *Hub) RunClient(client *Client) {
	h.register <- client
	go client.WritePump()
	go client.ReadPump()
}

// Additional methods and logic for WebSocketHub can go here

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			if _, ok := h.clients[client.SessionID]; !ok {
				h.clients[client.SessionID] = make(map[*Client]struct{})
			}
			h.clients[client.SessionID][client] = struct{}{}
			h.mu.Unlock()

			joined := Message{
				Type:      "join",
				SessionID: client.SessionID,
				ClientID:  client.ClientID,
				UserID:    client.UserID,
				Username:  client.Username,
				Timestamp: time.Now().UTC(),
			}
			h.Publish(client.SessionID, joined, client)

		case client := <-h.unregister:
			h.removeClient(client)
			left := Message{
				Type:      "leave",
				SessionID: client.SessionID,
				ClientID:  client.ClientID,
				UserID:    client.UserID,
				Username:  client.Username,
				Timestamp: time.Now().UTC(),
			}
			h.Publish(client.SessionID, left, client)

		case msg := <-h.broadcast:
			h.mu.RLock()
			sessionClients := h.clients[msg.SessionID]
			for c := range sessionClients {
				if msg.Sender != nil && c == msg.Sender {
					continue
				}
				select {
				case c.Send <- mustMarshal(msg.Payload):
				default:
					go h.removeClient(c)
				}
			}
			h.mu.RUnlock()
		}
	}
}

func (h *Hub) Publish(sessionID string, payload Message, sender *Client) {
	h.broadcast <- wsEnvelope{SessionID: sessionID, Payload: payload, Sender: sender}
}

func (h *Hub) removeClient(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if sessionClients, ok := h.clients[client.SessionID]; ok {
		if _, exists := sessionClients[client]; exists {
			delete(sessionClients, client)
			close(client.Send)
		}
		if len(sessionClients) == 0 {
			delete(h.clients, client.SessionID)
		}
	}
}

func (h *Hub) SessionPresence(sessionID string) []PresenceUser {
	h.mu.RLock()
	defer h.mu.RUnlock()

	sessionClients, ok := h.clients[sessionID]
	if !ok {
		return []PresenceUser{}
	}

	usersByID := make(map[string]PresenceUser)
	for client := range sessionClients {
		if client.UserID == "" {
			continue
		}
		usersByID[client.UserID] = PresenceUser{
			UserID:   client.UserID,
			Username: client.Username,
		}
	}

	result := make([]PresenceUser, 0, len(usersByID))
	for _, user := range usersByID {
		result = append(result, user)
	}

	return result
}

func (h *Hub) PresenceSnapshot() map[string][]PresenceUser {
	h.mu.RLock()
	defer h.mu.RUnlock()

	snapshot := make(map[string][]PresenceUser, len(h.clients))
	for sessionID, sessionClients := range h.clients {
		usersByID := make(map[string]PresenceUser)
		for client := range sessionClients {
			if client.UserID == "" {
				continue
			}
			usersByID[client.UserID] = PresenceUser{
				UserID:   client.UserID,
				Username: client.Username,
			}
		}

		users := make([]PresenceUser, 0, len(usersByID))
		for _, user := range usersByID {
			users = append(users, user)
		}

		snapshot[sessionID] = users
	}

	return snapshot
}

func (c *Client) ReadPump() {
	defer func() {
		c.Hub.unregister <- c
		_ = c.Conn.Close()
	}()

	_ = c.Conn.SetReadDeadline(time.Now().Add(pongWait))
	c.Conn.SetPongHandler(func(string) error {
		return c.Conn.SetReadDeadline(time.Now().Add(pongWait))
	})

	for {
		_, data, err := c.Conn.ReadMessage()
		if err != nil {
			return
		}
		if len(data) > c.Hub.maxMessageLen {
			log.Printf("ws message too large from user=%s", c.UserID)
			continue
		}

		var msg Message
		if err := json.Unmarshal(data, &msg); err != nil {
			continue
		}

		normalized, ok := normalizeInboundMessage(msg, c)
		if !ok {
			continue
		}

		c.Hub.Publish(c.SessionID, normalized, c)
	}
}

func (c *Client) WritePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		_ = c.Conn.Close()
	}()

	for {
		select {
		case msg, ok := <-c.Send:
			_ = c.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = c.Conn.WriteMessage(8, []byte{})
				return
			}
			if err := c.Conn.WriteMessage(1, msg); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.Conn.WriteMessage(9, nil); err != nil {
				return
			}
		}
	}
}

func mustMarshal(msg Message) []byte {
	b, err := json.Marshal(msg)
	if err != nil {
		return []byte(`{"type":"error","data":"marshal_failure"}`)
	}
	return b
}

func normalizeInboundMessage(msg Message, client *Client) (Message, bool) {
	normalized := Message{
		Type:      msg.Type,
		SessionID: client.SessionID,
		FileID:    msg.FileID,
		ClientID:  client.ClientID,
		UserID:    client.UserID,
		Username:  client.Username,
		Timestamp: time.Now().UTC(),
	}

	switch msg.Type {
	case "code_update":
		content, ok := extractCodeContent(msg.Data)
		if !ok {
			return Message{}, false
		}
		normalized.Data = map[string]interface{}{"content": content}
		return normalized, true
	case "cursor_update":
		cursorData, ok := extractCursorData(msg.Data)
		if !ok {
			return Message{}, false
		}
		normalized.Data = cursorData
		return normalized, true
	case "chat_message":
		text, ok := extractChatText(msg.Data)
		if !ok {
			return Message{}, false
		}
		normalized.Data = map[string]interface{}{"text": text}
		return normalized, true
	default:
		return Message{}, false
	}
}

func extractCodeContent(data interface{}) (string, bool) {
	payload, ok := data.(map[string]interface{})
	if !ok {
		return "", false
	}

	content, ok := payload["content"].(string)
	if !ok {
		return "", false
	}

	if len(content) > defaultMaxSize {
		return "", false
	}

	return content, true
}

func extractCursorData(data interface{}) (map[string]interface{}, bool) {
	payload, ok := data.(map[string]interface{})
	if !ok {
		return nil, false
	}

	line, ok := toPositiveInt(payload["line"])
	if !ok {
		return nil, false
	}

	column, ok := toPositiveInt(payload["column"])
	if !ok {
		return nil, false
	}

	selectionLine, hasSelectionLine := toPositiveInt(payload["selection_line"])
	selectionColumn, hasSelectionColumn := toPositiveInt(payload["selection_column"])

	normalized := map[string]interface{}{
		"line":   line,
		"column": column,
	}

	if hasSelectionLine {
		normalized["selection_line"] = selectionLine
	}
	if hasSelectionColumn {
		normalized["selection_column"] = selectionColumn
	}

	return normalized, true
}

func extractChatText(data interface{}) (string, bool) {
	payload, ok := data.(map[string]interface{})
	if !ok {
		return "", false
	}

	rawText, ok := payload["text"].(string)
	if !ok {
		return "", false
	}

	text := strings.TrimSpace(rawText)
	if text == "" || len(text) > 2000 {
		return "", false
	}

	return text, true
}

func toPositiveInt(value interface{}) (int, bool) {
	switch n := value.(type) {
	case float64:
		if n < 1 {
			return 0, false
		}
		return int(n), true
	case int:
		if n < 1 {
			return 0, false
		}
		return n, true
	default:
		return 0, false
	}
}
