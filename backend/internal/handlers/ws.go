package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/gorilla/websocket"

	"github.com/location-telemetry/backend/internal/hub"
	"github.com/location-telemetry/backend/internal/middleware"
	"github.com/location-telemetry/backend/internal/models"
)

// upgrader turns an HTTP request into a WebSocket. CheckOrigin is the
// WebSocket equivalent of CORS: browsers do NOT apply CORS to WebSockets,
// so the server must reject foreign origins itself (prevents CSWSH:
// cross-site WebSocket hijacking).
func (h *Handler) upgrader() *websocket.Upgrader {
	return &websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin: func(r *http.Request) bool {
			origin := r.Header.Get("Origin")
			if origin == "" {
				return true // non-browser clients (native, CLI tools) send no Origin
			}
			if middleware.OriginAllowed(h.Config.AllowedOrigins, origin) {
				return true
			}
			// Same-origin through a reverse proxy (nginx: Origin == http://<Host>).
			return origin == "http://"+r.Host || origin == "https://"+r.Host
		},
	}
}

// ServeWS handles GET /ws?token=JWT. Authentication happens BEFORE the upgrade
// so an unauthenticated client gets a plain 401, never an open socket.
func (h *Handler) ServeWS(w http.ResponseWriter, r *http.Request) {
	claims, err := h.Tokens.Parse(middleware.TokenFromRequest(r))
	if err != nil {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	conn, err := h.upgrader().Upgrade(w, r, nil)
	if err != nil {
		return // Upgrade already wrote an HTTP error response
	}
	c := hub.NewClient(h.Hub, conn, h, claims.Subject, claims.Username)
	c.Serve()
	c.Send(hub.TypeWelcome, map[string]string{"userId": c.UserID, "username": c.Username})
	h.Log.Info("ws connected", "user", c.Username, "clients", h.Hub.ClientCount())
}

type roomPayload struct {
	RoomID string `json:"roomId"`
}

type chatPayload struct {
	RoomID  string `json:"roomId"`
	Content string `json:"content"`
}

type watchPayload struct {
	Enabled bool `json:"enabled"`
}

// HandleEvent implements hub.EventHandler: one switch over every event type.
func (h *Handler) HandleEvent(ctx context.Context, c *hub.Client, ev hub.Event) {
	id := middleware.Identity{UserID: c.UserID, Username: c.Username}
	switch ev.Type {
	case hub.TypeJoinRoom, hub.TypeLeaveRoom:
		var p roomPayload
		if json.Unmarshal(ev.Payload, &p) != nil || !validRoom(p.RoomID) {
			c.SendError("invalid roomId")
			return
		}
		if ev.Type == hub.TypeJoinRoom {
			h.Hub.Join(c, p.RoomID)
		} else {
			h.Hub.Leave(c, p.RoomID)
		}

	case hub.TypeWatchLocations:
		var p watchPayload
		if json.Unmarshal(ev.Payload, &p) != nil {
			c.SendError("invalid payload")
			return
		}
		h.Hub.Watch(c, p.Enabled)

	case hub.TypeChatMessage:
		var p chatPayload
		if json.Unmarshal(ev.Payload, &p) != nil {
			c.SendError("invalid payload")
			return
		}
		h.Hub.Join(c, p.RoomID) // sending implies membership, so the sender sees the echo
		if _, err := h.postChat(ctx, id, p.RoomID, p.Content); err != nil {
			c.SendError(err.Error())
		}

	case hub.TypeLocationUpdate:
		var in models.LocationInput
		if json.Unmarshal(ev.Payload, &in) != nil {
			c.SendError("invalid payload")
			return
		}
		if _, err := h.recordLocation(ctx, id, in, "ws"); err != nil {
			c.SendError(err.Error())
		}

	default:
		c.SendError("unknown event type: " + ev.Type)
	}
}
