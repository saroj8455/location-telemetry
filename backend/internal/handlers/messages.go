package handlers

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/location-telemetry/backend/internal/hub"
	"github.com/location-telemetry/backend/internal/middleware"
	"github.com/location-telemetry/backend/internal/models"
)

// DefaultRooms always appear in the room list.
var DefaultRooms = []string{"general", "team", "random"}

var roomRe = regexp.MustCompile(`^[a-z0-9_-]{1,40}$`)

const maxMessageLen = 2000

func validRoom(id string) bool { return roomRe.MatchString(id) }

// Rooms handles GET /api/rooms: defaults + every room that has messages.
func (h *Handler) Rooms(w http.ResponseWriter, r *http.Request) {
	rooms := slices.Clone(DefaultRooms)
	if h.Messages != nil {
		if extra, err := h.Messages.Rooms(r.Context()); err == nil {
			for _, room := range extra {
				if !slices.Contains(rooms, room) {
					rooms = append(rooms, room)
				}
			}
		}
	}
	writeJSON(w, http.StatusOK, rooms)
}

// ListMessages handles GET /api/messages/{roomId}?limit=50&before=RFC3339.
func (h *Handler) ListMessages(w http.ResponseWriter, r *http.Request) {
	room := r.PathValue("roomId")
	if !validRoom(room) {
		writeError(w, http.StatusBadRequest, "roomId must match [a-z0-9_-]{1,40}")
		return
	}
	limit := int64(50)
	if n, err := strconv.ParseInt(r.URL.Query().Get("limit"), 10, 64); err == nil && n > 0 && n <= 200 {
		limit = n
	}
	before := time.Now().Add(time.Minute)
	if b := r.URL.Query().Get("before"); b != "" {
		t, err := time.Parse(time.RFC3339Nano, b)
		if err != nil {
			writeError(w, http.StatusBadRequest, "before must be RFC3339")
			return
		}
		before = t
	}
	if h.Messages == nil {
		dbUnavailable(w)
		return
	}
	msgs, err := h.Messages.ListByRoom(r.Context(), room, before, limit)
	if err != nil {
		h.Log.Error("list messages", "error", err)
		writeError(w, http.StatusInternalServerError, "could not load messages")
		return
	}
	writeJSON(w, http.StatusOK, msgs)
}

// postChat validates, saves and broadcasts a chat message (used by the WebSocket handler).
func (h *Handler) postChat(ctx context.Context, id middleware.Identity, room, content string) (*models.Message, error) {
	content = strings.TrimSpace(content)
	switch {
	case !validRoom(room):
		return nil, errors.New("invalid roomId")
	case content == "" || utf8.RuneCountInString(content) > maxMessageLen:
		return nil, errors.New("message must be 1-2000 characters")
	case h.Messages == nil:
		return nil, errors.New("database unavailable")
	}
	msg := &models.Message{
		RoomID: room, SenderID: id.UserID, SenderName: id.Username,
		Content: content, Timestamp: time.Now().UTC(),
	}
	// Persist FIRST, then broadcast: clients only ever see messages that are saved.
	if err := h.Messages.Insert(ctx, msg); err != nil {
		h.Log.Error("insert message", "error", err)
		return nil, errors.New("could not save message")
	}
	if data, err := hub.NewEvent(hub.TypeChatMessage, msg); err == nil {
		h.Hub.BroadcastToRoom(room, data)
	}
	return msg, nil
}
