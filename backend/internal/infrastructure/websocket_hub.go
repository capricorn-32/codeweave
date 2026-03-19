package infrastructure

import (
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/codeweave/backend/internal/domain"
)

type wsEnvelope struct {
	SessionID string
	Payload   domain.WSMessage
	Sender    *WSClient
}

type WebSocketHub struct {
	clients       map[string]map[*WSClient]struct{}
	register      chan *WSClient
	unregister    chan *WSClient
	broadcast     chan wsEnvelope
	mu            sync.RWMutex
	maxMessageLen int
}

type WSClient struct {
	Hub       *WebSocketHub
	Conn      WSConn
	Send      chan []byte
	SessionID string
	UserID    string
	Username  string
}

type WSConn interface {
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

func NewWebSocketHub() *WebSocketHub {
	return &WebSocketHub{
		clients:       make(map[string]map[*WSClient]struct{}),
		register:      make(chan *WSClient),
		unregister:    make(chan *WSClient),
		broadcast:     make(chan wsEnvelope, 128),
		maxMessageLen: defaultMaxSize,
	}
}

func (h *WebSocketHub) RunClient(client *WSClient) {
	h.register <- client
	go client.WritePump()
	go client.ReadPump()
}

// Additional methods and logic for WebSocketHub can go here

func (h *WebSocketHub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			if _, ok := h.clients[client.SessionID]; !ok {
				h.clients[client.SessionID] = make(map[*WSClient]struct{})
			}
			h.clients[client.SessionID][client] = struct{}{}
			h.mu.Unlock()

			joined := domain.WSMessage{
				Type:      "join",
				SessionID: client.SessionID,
				UserID:    client.UserID,
				Username:  client.Username,
				Timestamp: time.Now().UTC(),
			}
			h.Publish(client.SessionID, joined, client)

		case client := <-h.unregister:
			h.removeClient(client)
			left := domain.WSMessage{
				Type:      "leave",
				SessionID: client.SessionID,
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

func (h *WebSocketHub) Publish(sessionID string, payload domain.WSMessage, sender *WSClient) {
	h.broadcast <- wsEnvelope{SessionID: sessionID, Payload: payload, Sender: sender}
}

func (h *WebSocketHub) removeClient(client *WSClient) {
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

func (c *WSClient) ReadPump() {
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

		var msg domain.WSMessage
		if err := json.Unmarshal(data, &msg); err != nil {
			continue
		}

		msg.SessionID = c.SessionID
		msg.UserID = c.UserID
		if msg.Username == "" {
			msg.Username = c.Username
		}
		if msg.Timestamp.IsZero() {
			msg.Timestamp = time.Now().UTC()
		}
		c.Hub.Publish(c.SessionID, msg, c)
	}
}

func (c *WSClient) WritePump() {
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

func mustMarshal(msg domain.WSMessage) []byte {
	b, err := json.Marshal(msg)
	if err != nil {
		return []byte(`{"type":"error","data":"marshal_failure"}`)
	}
	return b
}
