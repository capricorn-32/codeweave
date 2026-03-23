package websocket

import (
	"encoding/json"
	"testing"
	"time"
)

type fakeConn struct{}

func (f *fakeConn) ReadMessage() (int, []byte, error) { return 0, nil, nil }
func (f *fakeConn) WriteMessage(int, []byte) error    { return nil }
func (f *fakeConn) Close() error                      { return nil }
func (f *fakeConn) SetReadDeadline(time.Time) error   { return nil }
func (f *fakeConn) SetWriteDeadline(time.Time) error  { return nil }
func (f *fakeConn) SetPongHandler(func(string) error) {}

func TestWebSocketHubBroadcastBySession(t *testing.T) {
	hub := NewHub()
	go hub.Run()

	sender := &Client{Hub: hub, Conn: &fakeConn{}, Send: make(chan []byte, 8), SessionID: "s1", UserID: "u1", Username: "alice"}
	receiver := &Client{Hub: hub, Conn: &fakeConn{}, Send: make(chan []byte, 8), SessionID: "s1", UserID: "u2", Username: "bob"}
	other := &Client{Hub: hub, Conn: &fakeConn{}, Send: make(chan []byte, 8), SessionID: "s2", UserID: "u3", Username: "eve"}

	hub.register <- sender
	hub.register <- receiver
	hub.register <- other
	time.Sleep(50 * time.Millisecond)
	drain := func(ch chan []byte) {
		for {
			select {
			case <-ch:
			default:
				return
			}
		}
	}
	drain(sender.Send)
	drain(receiver.Send)
	drain(other.Send)

	hub.Publish("s1", Message{Type: "edit", SessionID: "s1", UserID: "u1", Username: "alice", Data: "x", Timestamp: time.Now().UTC()}, sender)

	deadline := time.After(time.Second)
	for {
		select {
		case raw := <-receiver.Send:
			var got Message
			if err := json.Unmarshal(raw, &got); err != nil {
				t.Fatalf("unmarshal failed: %v", err)
			}
			if got.Type == "edit" {
				if got.SessionID != "s1" {
					t.Fatalf("unexpected payload: %+v", got)
				}
				goto done
			}
		case <-deadline:
			t.Fatalf("receiver did not receive edit broadcast")
		}
	}

done:
	for {
		select {
		case raw := <-sender.Send:
			var got Message
			_ = json.Unmarshal(raw, &got)
			if got.Type == "edit" {
				t.Fatalf("sender should not get own edit broadcast")
			}
		default:
			goto checkOther
		}
	}

checkOther:
	for {
		select {
		case raw := <-other.Send:
			var got Message
			_ = json.Unmarshal(raw, &got)
			if got.Type == "edit" {
				t.Fatalf("other session should not get edit message")
			}
		default:
			return
		}
	}
}
