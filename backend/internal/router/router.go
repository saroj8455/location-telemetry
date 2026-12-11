// Package router wires URLs to handlers and wraps them in middleware.
//
// Standard library only: Go 1.22+ http.ServeMux understands method + path
// patterns with wildcards ("GET /api/messages/{roomId}" → r.PathValue("roomId")).
package router

import (
	"log/slog"
	"net/http"

	"github.com/location-telemetry/backend/internal/handlers"
	"github.com/location-telemetry/backend/internal/middleware"
)

// New returns the fully wrapped HTTP handler.
func New(h *handlers.Handler, log *slog.Logger) http.Handler {
	mux := http.NewServeMux()
	protected := middleware.RequireAuth(h.Tokens)
	auth := func(f http.HandlerFunc) http.Handler { return protected(f) }

	// Public
	mux.HandleFunc("GET /api/hello", h.Hello)
	mux.HandleFunc("GET /api/health", h.Health)
	mux.HandleFunc("GET /api/summary", h.Summary)
	mux.HandleFunc("POST /api/auth/register", h.Register)
	mux.HandleFunc("POST /api/auth/login", h.Login)

	// Protected (JWT)
	mux.Handle("GET /api/auth/me", auth(h.Me))
	mux.Handle("GET /api/rooms", auth(h.Rooms))
	mux.Handle("GET /api/messages/{roomId}", auth(h.ListMessages))
	mux.Handle("POST /api/location/ping", auth(h.LocationPing))
	mux.Handle("GET /api/locations/latest", auth(h.LatestLocations))
	mux.Handle("GET /api/locations/nearby", auth(h.NearbyLocations))
	mux.Handle("GET /api/locations/history/{deviceId}", auth(h.LocationHistory))

	// WebSocket: authenticates itself (token in query) before upgrading.
	mux.HandleFunc("GET /ws", h.ServeWS)

	// Outermost first: recover → log → CORS → routes.
	return middleware.Chain(mux,
		middleware.Recoverer(log),
		middleware.Logging(log),
		middleware.CORS(h.Config.AllowedOrigins),
	)
}
