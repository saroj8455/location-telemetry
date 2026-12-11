// Command server is the entry point of the Location Telemetry backend.
//
// Startup order: load config -> connect MongoDB -> build router -> serve,
// then shut down gracefully on SIGINT/SIGTERM (what `docker stop` sends).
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

	"github.com/location-telemetry/backend/internal/config"
	"github.com/location-telemetry/backend/internal/database"
	"github.com/location-telemetry/backend/internal/handlers"
	"github.com/location-telemetry/backend/internal/router"
)

func main() {
	// `server -healthcheck` lets the Docker HEALTHCHECK probe the API without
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

	// MongoDB is optional at boot: if it is missing or unreachable the API
	// still starts and /api/summary reports the problem (degraded mode).
	var mongo *database.Mongo
	var mongoErr error
	if cfg.MongoURI == "" {
		log.Warn("MONGODB_URI not set; running without database")
	} else if mongo, mongoErr = database.Connect(ctx, cfg.MongoURI, cfg.MongoDatabase); mongoErr != nil {
		log.Error("mongodb connection failed", "error", mongoErr)
	} else {
		log.Info("connected to mongodb", "database", cfg.MongoDatabase)
	}

	h := handlers.New(cfg, mongo, mongoErr, log)
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router.New(h, cfg.AllowedOrigins, log),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Info("http server listening", "port", cfg.Port, "env", cfg.Env)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("http server error", "error", err)
			stop()
		}
	}()

	<-ctx.Done() // wait for a shutdown signal
	log.Info("shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("graceful shutdown failed", "error", err)
	}
	if mongo != nil {
		_ = mongo.Close(shutdownCtx)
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
