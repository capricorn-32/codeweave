package websocket

import "time"

// Message is exchanged over realtime channels.
type Message struct {
	Type      string      `json:"type"`
	SessionID string      `json:"session_id"`
	FileID    string      `json:"file_id,omitempty"`
	ClientID  string      `json:"client_id,omitempty"`
	UserID    string      `json:"user_id"`
	Username  string      `json:"username"`
	Data      interface{} `json:"data"`
	Timestamp time.Time   `json:"timestamp"`
}

// PresenceUser is a session presence entry.
type PresenceUser struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
}
