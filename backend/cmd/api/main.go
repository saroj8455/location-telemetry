// Command api is the entry point of the Location Telemetry backend.
//
// Startup order: config → MongoDB (+indexes) → repositories → JWT → hub →
// router → serve; then graceful shutdown on SIGINT/SIGTERM (`docker stop`).
package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/location-telemetry/backend/internal/auth"
	"github.com/location-telemetry/backend/internal/config"
	"github.com/location-telemetry/backend/internal/database"
	"github.com/location-telemetry/backend/internal/handlers"
	"github.com/location-telemetry/backend/internal/hub"
	"github.com/location-telemetry/backend/internal/repository"
	"github.com/location-telemetry/backend/internal/router"
)

func main() {
	// `api -healthcheck` lets the Docker HEALTHCHECK probe the API without
	// curl/wget, which do not exist in the minimal distroless image.
	healthcheck := flag.Bool("healthcheck", false, "probe /api/health and exit")
	flag.Parse()

	cfg := config.Load()
	if *healthcheck {
		os.Exit(runHealthcheck(cfg.Port))
	}

	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	deps := handlers.Deps{Config: cfg, Log: log}

	// MongoDB is optional at boot: if missing/unreachable the API still starts
	// and /api/summary reports why (degraded mode); DB routes answer 503.
	if cfg.MongoURI == "" {
		log.Warn("MONGODB_URI not set; running without database")
	} else if m, err := database.Connect(ctx, cfg.MongoURI, cfg.MongoDatabase); err != nil {
		deps.MongoErr = err
		log.Error("mongodb connection failed", "error", err)
	} else {
		log.Info("connected to mongodb", "database", cfg.MongoDatabase)
		m.EnsureIndexes(ctx, cfg.LocationTTLDays, log)
		deps.Mongo = m
		deps.Users = repository.NewUsers(m)
		deps.Messages = repository.NewMessages(m)
		deps.Locations = repository.NewLocations(m)
	}

	tokens, generated := auth.NewTokenManager(cfg.JWTSecret, cfg.JWTTTL)
	if generated {
		log.Warn("JWT_SECRET not set: using a random secret, all tokens become invalid on restart")
	}
	deps.Tokens = tokens

	deps.Hub = hub.New(log)
	go deps.Hub.Run()

	h := handlers.New(deps)
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router.New(h, log),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second, // hijacked WebSocket conns are not affected
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Info("http server listening", "port", cfg.Port, "env", cfg.Env, "origins", cfg.AllowedOrigins)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("http server error", "error", err)
			stop()
		}
	}()

	<-ctx.Done() // wait for a shutdown signal
	log.Info("shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil { // stop accepting, drain HTTP requests
		log.Error("graceful shutdown failed", "error", err)
	}
	deps.Hub.Stop() // close every WebSocket (Shutdown does not track hijacked conns)
	if deps.Mongo != nil {
		_ = deps.Mongo.Close(shutdownCtx)
	}
	log.Info("bye")
}

func runHealthcheck(port string) int {
	client := http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get("http://127.0.0.1:" + port + "/api/health")
	if err != nil || resp.StatusCode != http.StatusOK {
		return 1
	}
	_ = resp.Body.Close()
	return 0
}
