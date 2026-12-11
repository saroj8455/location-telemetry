package hub

import (
	"context"
	"encoding/json"
	"time"

	"github.com/gorilla/websocket"
)

// Timing constants (same pattern as the gorilla/websocket chat example).
const (
	writeWait      = 10 * time.Second    // max time to write one frame
	pongWait       = 60 * time.Second    // peer must answer a ping within this
	pingPeriod     = (pongWait * 9) / 10 // send pings slightly more often than pongWait
	maxMessageSize = 8 * 1024            // bytes; protects memory from huge frames
	sendBuffer     = 64                  // queued outbound frames per client
)

// EventHandler processes one inbound event (implemented by package handlers).
type EventHandler interface {
	HandleEvent(ctx context.Context, c *Client, ev Event)
}

// Client is one WebSocket connection of an authenticated user.
type Client struct {
	hub      *Hub
	conn     *websocket.Conn
	send     chan []byte
	rooms    map[string]bool // touched only by the hub goroutine
	handler  EventHandler
	UserID   string
	Username string
}

// NewClient wraps an upgraded connection. conn may be nil in tests.
func NewClient(h *Hub, conn *websocket.Conn, handler EventHandler, userID, username string) *Client {
	return &Client{
		hub: h, conn: conn, handler: handler,
		send: make(chan []byte, sendBuffer), rooms: map[string]bool{},
		UserID: userID, Username: username,
	}
}

// Serve registers the client and starts its pumps. It returns immediately.
func (c *Client) Serve() {
	send(c.hub, c.hub.register, c)
	go c.writePump()
	go c.readPump()
}

// readPump reads frames until the connection fails, then unregisters.
func (c *Client) readPump() {
	defer func() {
		send(c.hub, c.hub.unregister, c)
		_ = c.conn.Close()
	}()
	c.conn.SetReadLimit(maxMessageSize)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(pongWait)) // peer alive: extend
	})

	for {
		_, data, err := c.conn.ReadMessage()
		if err != nil {
			return // closed, timed out or protocol error
		}
		var ev Event
		if err := json.Unmarshal(data, &ev); err != nil || ev.Type == "" {
			c.SendError("invalid event: expected {\"type\":...,\"payload\":...}")
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		c.handler.HandleEvent(ctx, c, ev)
		cancel()
	}
}

// writePump is the ONLY goroutine that writes to the connection.
func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		_ = c.conn.Close()
	}()
	for {
		select {
		case msg, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok { // hub closed the channel
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// Send queues an event for this client only.
func (c *Client) Send(typ string, payload any) {
	if data, err := NewEvent(typ, payload); err == nil {
		c.hub.SendTo(c, data)
	}
}

// SendError queues an ERROR event for this client.
func (c *Client) SendError(msg string) { c.Send(TypeError, map[string]string{"message": msg}) }
