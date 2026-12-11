package handlers

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/location-telemetry/backend/internal/config"
)

func newTestHandler() *Handler {
	cfg := config.Config{AppName: "test", AppVersion: "0.0.0", Env: "test", MongoDatabase: "db"}
	return New(cfg, nil, nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func TestHello(t *testing.T) {
	rec := httptest.NewRecorder()
	newTestHandler().Hello(rec, httptest.NewRequest(http.MethodGet, "/api/hello", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var body map[string]string
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	if body["message"] == "" {
		t.Fatal("expected a message")
	}
}

func TestSummaryWithoutDatabase(t *testing.T) {
	rec := httptest.NewRecorder()
	newTestHandler().Summary(rec, httptest.NewRequest(http.MethodGet, "/api/summary", nil))

	var s Summary
	if err := json.Unmarshal(rec.Body.Bytes(), &s); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if s.Database.Configured || s.Database.Connected {
		t.Fatalf("database should be unconfigured, got %+v", s.Database)
	}
	if len(s.Endpoints) != len(Endpoints) {
		t.Fatalf("endpoints = %d, want %d", len(s.Endpoints), len(Endpoints))
	}
}
