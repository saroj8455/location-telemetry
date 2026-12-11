// Package handlers contains the HTTP handlers (the "controller" layer).
package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"runtime"
	"time"

	"github.com/location-telemetry/backend/internal/config"
	"github.com/location-telemetry/backend/internal/database"
)

// Handler carries the dependencies every handler needs (dependency injection
// via a struct instead of globals keeps handlers testable).
type Handler struct {
	cfg       config.Config
	mongo     *database.Mongo // nil when MongoDB is not configured/reachable
	mongoErr  error           // startup connection error, if any
	log       *slog.Logger
	startedAt time.Time
}

// New builds a Handler.
func New(cfg config.Config, mongo *database.Mongo, mongoErr error, log *slog.Logger) *Handler {
	return &Handler{cfg: cfg, mongo: mongo, mongoErr: mongoErr, log: log, startedAt: time.Now()}
}

// Endpoints is the public route list, also returned by /api/summary.
var Endpoints = []Endpoint{
	{Method: "GET", Path: "/api/hello", Description: "Hello world greeting"},
	{Method: "GET", Path: "/api/health", Description: "Liveness probe"},
	{Method: "GET", Path: "/api/summary", Description: "API summary incl. database status"},
}

// Endpoint describes one route.
type Endpoint struct {
	Method      string `json:"method"`
	Path        string `json:"path"`
	Description string `json:"description"`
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
	writeJSON(w, http.StatusOK, Summary{
		Message:       "Hello, World! The Go backend is up and talking to Angular.",
		App:           h.cfg.AppName,
		Version:       h.cfg.AppVersion,
		Environment:   h.cfg.Env,
		GoVersion:     runtime.Version(),
		ServerTime:    time.Now().UTC(),
		UptimeSeconds: int64(time.Since(h.startedAt).Seconds()),
		Database:      h.dbStatus(r),
		Endpoints:     Endpoints,
	})
}

func (h *Handler) dbStatus(r *http.Request) DatabaseStatus {
	s := DatabaseStatus{Configured: h.cfg.MongoURI != "", Name: h.cfg.MongoDatabase}
	switch {
	case !s.Configured:
		s.Error = "MONGODB_URI is not set in .env"
	case h.mongo == nil:
		if h.mongoErr != nil {
			s.Error = h.mongoErr.Error()
		}
	default:
		latency, err := h.mongo.Ping(r.Context())
		if err != nil {
			s.Error = err.Error()
		} else {
			s.Connected = true
			s.LatencyMs = float64(latency.Microseconds()) / 1000
		}
	}
	return s
}

// writeJSON serialises v as JSON with the given status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
