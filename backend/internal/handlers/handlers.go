// Package handlers contains the HTTP and WebSocket handlers (the "controller" layer).
package handlers

import (
	"log/slog"
	"net/http"
	"runtime"
	"time"

	"github.com/location-telemetry/backend/internal/auth"
	"github.com/location-telemetry/backend/internal/config"
	"github.com/location-telemetry/backend/internal/database"
	"github.com/location-telemetry/backend/internal/hub"
)

// Deps are everything the handlers need. Stores are nil when MongoDB is not
// available; handlers that need them answer 503 (degraded mode).
type Deps struct {
	Config    config.Config
	Mongo     *database.Mongo
	MongoErr  error
	Log       *slog.Logger
	Tokens    *auth.TokenManager
	Hub       *hub.Hub
	Users     UserStore
	Messages  MessageStore
	Locations LocationStore
}

// Handler carries the dependencies (injected via a struct, not globals → testable).
type Handler struct {
	Deps
	startedAt time.Time
}

// New builds a Handler.
func New(d Deps) *Handler { return &Handler{Deps: d, startedAt: time.Now()} }

// Endpoint describes one route (listed by /api/summary and on the dashboard).
type Endpoint struct {
	Method      string `json:"method"`
	Path        string `json:"path"`
	Description string `json:"description"`
	Auth        bool   `json:"auth"`
}

// Endpoints is the public route list. Keep in sync with router.go.
var Endpoints = []Endpoint{
	{"GET", "/api/hello", "Hello world greeting", false},
	{"GET", "/api/health", "Liveness probe", false},
	{"GET", "/api/summary", "API summary incl. database + hub status", false},
	{"POST", "/api/auth/register", "Create account → JWT", false},
	{"POST", "/api/auth/login", "Login → JWT", false},
	{"GET", "/api/auth/me", "Current user", true},
	{"GET", "/api/rooms", "Chat rooms", true},
	{"GET", "/api/messages/{roomId}", "Room history (?limit=&before=)", true},
	{"POST", "/api/location/ping", "HTTP location update (background fallback)", true},
	{"GET", "/api/locations/latest", "Latest position of every device (?sinceMinutes=)", true},
	{"GET", "/api/locations/nearby", "Devices near a point (?lat=&lng=&radius=)", true},
	{"GET", "/api/locations/history/{deviceId}", "Track of one device (?sinceMinutes=)", true},
	{"GET", "/ws?token=", "WebSocket: CHAT_MESSAGE, LOCATION_UPDATE, JOIN_ROOM, WATCH_LOCATIONS", true},
}

// DatabaseStatus reports the MongoDB connection state.
type DatabaseStatus struct {
	Configured bool    `json:"configured"`
	Connected  bool    `json:"connected"`
	Name       string  `json:"name"`
	LatencyMs  float64 `json:"latencyMs,omitempty"`
	Error      string  `json:"error,omitempty"`
}

// Summary is the payload of GET /api/summary.
type Summary struct {
	Message       string         `json:"message"`
	App           string         `json:"app"`
	Version       string         `json:"version"`
	Environment   string         `json:"environment"`
	GoVersion     string         `json:"goVersion"`
	ServerTime    time.Time      `json:"serverTime"`
	UptimeSeconds int64          `json:"uptimeSeconds"`
	Database      DatabaseStatus `json:"database"`
	WSClients     int            `json:"wsClients"`
	Endpoints     []Endpoint     `json:"endpoints"`
}

// Hello handles GET /api/hello.
func (h *Handler) Hello(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"message": "Hello, World from Go!"})
}

// Health handles GET /api/health (used by the Docker healthcheck).
func (h *Handler) Health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// Summary handles GET /api/summary.
func (h *Handler) Summary(w http.ResponseWriter, r *http.Request) {
	clients := 0
	if h.Hub != nil {
		clients = h.Hub.ClientCount()
	}
	writeJSON(w, http.StatusOK, Summary{
		Message:       "Hello, World! The Go backend is up and talking to Angular.",
		App:           h.Config.AppName,
		Version:       h.Config.AppVersion,
		Environment:   h.Config.Env,
		GoVersion:     runtime.Version(),
		ServerTime:    time.Now().UTC(),
		UptimeSeconds: int64(time.Since(h.startedAt).Seconds()),
		Database:      h.dbStatus(r),
		WSClients:     clients,
		Endpoints:     Endpoints,
	})
}

func (h *Handler) dbStatus(r *http.Request) DatabaseStatus {
	s := DatabaseStatus{Configured: h.Config.MongoURI != "", Name: h.Config.MongoDatabase}
	switch {
	case !s.Configured:
		s.Error = "MONGODB_URI is not set in .env"
	case h.Mongo == nil:
		if h.MongoErr != nil {
			s.Error = h.MongoErr.Error()
		}
	default:
		latency, err := h.Mongo.Ping(r.Context())
		if err != nil {
			s.Error = err.Error()
		} else {
			s.Connected = true
			s.LatencyMs = float64(latency.Microseconds()) / 1000
		}
	}
	return s
}
