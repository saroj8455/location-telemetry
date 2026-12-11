// Package hub is the real-time WebSocket hub.
//
// Concurrency model ("share memory by communicating"):
//   - ONE goroutine (Run) owns the maps of clients, rooms and watchers.
//   - Everyone else talks to it through channels, so no mutex is needed.
//   - Each client has two goroutines: readPump (socket → handler) and
//     writePump (send channel → socket). Only writePump writes to the conn,
//     which satisfies gorilla/websocket's "one concurrent writer" rule.
//
// The hub knows nothing about MongoDB: incoming events are passed to an
// EventHandler (implemented in package handlers) which persists and then
// asks the hub to broadcast.
package hub

import (
	"encoding/json"
	"log/slog"
	"sync/atomic"
)

// Event types shared by client and server.
const (
	TypeChatMessage    = "CHAT_MESSAGE"    // c→s {roomId, content}  s→c Message
	TypeLocationUpdate = "LOCATION_UPDATE" // c→s LocationInput      s→c Location
	TypeJoinRoom       = "JOIN_ROOM"       // c→s {roomId}
	TypeLeaveRoom      = "LEAVE_ROOM"      // c→s {roomId}
	TypeWatchLocations = "WATCH_LOCATIONS" // c→s {enabled}
	TypeWelcome        = "WELCOME"         // s→c {userId, username}
	TypeError          = "ERROR"           // s→c {message}
)

// Event is the envelope for every WebSocket frame: {"type": "...", "payload": {...}}.
type Event struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

// NewEvent marshals a payload into a ready-to-send frame.
func NewEvent(typ string, payload any) ([]byte, error) {
	p, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	return json.Marshal(Event{Type: typ, Payload: p})
}

// target says who receives an outbound frame (exactly one field is set).
type outbound struct {
	room     string
	watchers bool
	client   *Client
	data     []byte
}

type membership struct {
	client *Client
	room   string
}

type watchReq struct {
	client  *Client
	enabled bool
}

// Hub routes frames between clients.
type Hub struct {
	register   chan *Client
	unregister chan *Client
	join       chan membership
	leave      chan membership
	watch      chan watchReq
	outbound   chan outbound
	stop       chan struct{}

	// Owned exclusively by Run().
	clients  map[*Client]bool
	rooms    map[string]map[*Client]bool
	watchers map[*Client]bool

	count atomic.Int64 // readable from any goroutine (for /api/summary)
	log   *slog.Logger
}

// New creates a hub. Call Run in its own goroutine.
func New(log *slog.Logger) *Hub {
	return &Hub{
		register:   make(chan *Client),
		unregister: make(chan *Client),
		join:       make(chan membership),
		leave:      make(chan membership),
		watch:      make(chan watchReq),
		outbound:   make(chan outbound, 256),
		stop:       make(chan struct{}),
		clients:    map[*Client]bool{},
		rooms:      map[string]map[*Client]bool{},
		watchers:   map[*Client]bool{},
		log:        log,
	}
}

// Run is the hub's event loop. It is the only code that touches the maps.
func (h *Hub) Run() {
	for {
		select {
		case c := <-h.register:
			h.clients[c] = true
			h.count.Store(int64(len(h.clients)))

		case c := <-h.unregister:
			h.remove(c)

		case m := <-h.join:
			if !h.clients[m.client] {
				continue
			}
			if h.rooms[m.room] == nil {
				h.rooms[m.room] = map[*Client]bool{}
			}
			h.rooms[m.room][m.client] = true
			m.client.rooms[m.room] = true

		case m := <-h.leave:
			h.leaveRoom(m.client, m.room)

		case w := <-h.watch:
			if !h.clients[w.client] {
				continue
			}
			if w.enabled {
				h.watchers[w.client] = true
			} else {
				delete(h.watchers, w.client)
			}

		case o := <-h.outbound:
			switch {
			case o.client != nil:
				if h.clients[o.client] {
					h.deliver(o.client, o.data)
				}
			case o.watchers:
				for c := range h.watchers {
					h.deliver(c, o.data)
				}
			default:
				for c := range h.rooms[o.room] {
					h.deliver(c, o.data)
				}
			}

		case <-h.stop:
			for c := range h.clients {
				h.remove(c)
			}
			return
		}
	}
}

// deliver never blocks the hub: a client whose buffer is full is too slow
// and gets disconnected (its writePump sees the closed channel and exits).
func (h *Hub) deliver(c *Client, data []byte) {
	select {
	case c.send <- data:
	default:
		h.log.Warn("ws client too slow, dropping", "user", c.Username)
		h.remove(c)
	}
}

func (h *Hub) remove(c *Client) {
	if !h.clients[c] {
		return
	}
	for room := range c.rooms {
		h.leaveRoom(c, room)
	}
	delete(h.watchers, c)
	delete(h.clients, c)
	close(c.send) // tells writePump to send a close frame and exit
	h.count.Store(int64(len(h.clients)))
}

func (h *Hub) leaveRoom(c *Client, room string) {
	if members := h.rooms[room]; members != nil {
		delete(members, c)
		if len(members) == 0 {
			delete(h.rooms, room) // don't leak empty rooms
		}
	}
	delete(c.rooms, room)
}

// ---- Thread-safe API used by clients and handlers ----
// Every call selects on h.stop too, so nothing blocks forever after shutdown.

func send[T any](h *Hub, ch chan T, v T) {
	select {
	case ch <- v:
	case <-h.stop:
	}
}

// Join adds a client to a room.
func (h *Hub) Join(c *Client, room string) { send(h, h.join, membership{c, room}) }

// Leave removes a client from a room.
func (h *Hub) Leave(c *Client, room string) { send(h, h.leave, membership{c, room}) }

// Watch subscribes/unsubscribes a client to live location updates.
func (h *Hub) Watch(c *Client, enabled bool) { send(h, h.watch, watchReq{c, enabled}) }

// BroadcastToRoom sends a frame to every member of a room.
func (h *Hub) BroadcastToRoom(room string, data []byte) {
	send(h, h.outbound, outbound{room: room, data: data})
}

// BroadcastToWatchers sends a frame to every client watching locations.
func (h *Hub) BroadcastToWatchers(data []byte) {
	send(h, h.outbound, outbound{watchers: true, data: data})
}

// SendTo sends a frame to one client.
func (h *Hub) SendTo(c *Client, data []byte) { send(h, h.outbound, outbound{client: c, data: data}) }

// ClientCount returns the number of connected clients.
func (h *Hub) ClientCount() int { return int(h.count.Load()) }

// Stop disconnects everyone and ends Run. Safe to call once.
func (h *Hub) Stop() { close(h.stop) }
