package handlers

import (
	"context"
	"errors"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/location-telemetry/backend/internal/hub"
	"github.com/location-telemetry/backend/internal/middleware"
	"github.com/location-telemetry/backend/internal/models"
)

// validateLocation checks ranges and normalises the input.
func validateLocation(in *models.LocationInput) error {
	in.DeviceID = strings.TrimSpace(in.DeviceID)
	switch {
	case in.DeviceID == "" || len(in.DeviceID) > 64:
		return errors.New("deviceId is required (max 64 chars)")
	case math.IsNaN(in.Latitude) || in.Latitude < -90 || in.Latitude > 90:
		return errors.New("latitude must be between -90 and 90")
	case math.IsNaN(in.Longitude) || in.Longitude < -180 || in.Longitude > 180:
		return errors.New("longitude must be between -180 and 180")
	case in.Accuracy < 0:
		return errors.New("accuracy must be >= 0")
	}
	return nil
}

// recordLocation is shared by the WebSocket LOCATION_UPDATE event and the
// HTTP ping endpoint: validate → save → broadcast to watchers.
func (h *Handler) recordLocation(ctx context.Context, id middleware.Identity, in models.LocationInput, source string) (*models.Location, error) {
	if err := validateLocation(&in); err != nil {
		return nil, err
	}
	if h.Locations == nil {
		return nil, errors.New("database unavailable")
	}
	ts := time.Now().UTC()
	// Accept device time (background batches arrive late) but never from the future.
	if in.Timestamp != nil && !in.Timestamp.IsZero() && in.Timestamp.Before(ts.Add(time.Minute)) {
		ts = in.Timestamp.UTC()
	}
	loc := &models.Location{
		DeviceID: in.DeviceID, UserID: id.UserID, Username: id.Username,
		Latitude: in.Latitude, Longitude: in.Longitude, Accuracy: in.Accuracy,
		Speed: in.Speed, Heading: in.Heading,
		Point: models.NewPoint(in.Latitude, in.Longitude), Source: source, Timestamp: ts,
	}
	if err := h.Locations.Insert(ctx, loc); err != nil {
		h.Log.Error("insert location", "error", err)
		return nil, errors.New("could not save location")
	}
	if data, err := hub.NewEvent(hub.TypeLocationUpdate, loc); err == nil {
		h.Hub.BroadcastToWatchers(data)
	}
	return loc, nil
}

// LocationPing handles POST /api/location/ping: the HTTP fallback used by the
// mobile app when it is in the background and its WebSocket is suspended.
func (h *Handler) LocationPing(w http.ResponseWriter, r *http.Request) {
	id, _ := middleware.IdentityFrom(r.Context())
	var in models.LocationInput
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	loc, err := h.recordLocation(r.Context(), id, in, "http")
	if err != nil {
		status := http.StatusBadRequest
		if h.Locations == nil {
			status = http.StatusServiceUnavailable
		}
		writeError(w, status, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, loc)
}

// LatestLocations handles GET /api/locations/latest?sinceMinutes=1440.
func (h *Handler) LatestLocations(w http.ResponseWriter, r *http.Request) {
	if h.Locations == nil {
		dbUnavailable(w)
		return
	}
	since := time.Now().Add(-time.Duration(queryInt(r, "sinceMinutes", 1440, 1, 60*24*30)) * time.Minute)
	locs, err := h.Locations.Latest(r.Context(), since)
	if err != nil {
		h.Log.Error("latest locations", "error", err)
		writeError(w, http.StatusInternalServerError, "could not load locations")
		return
	}
	writeJSON(w, http.StatusOK, locs)
}

// NearbyLocations handles GET /api/locations/nearby?lat=&lng=&radius=meters (2dsphere query).
func (h *Handler) NearbyLocations(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	lat, err1 := strconv.ParseFloat(q.Get("lat"), 64)
	lng, err2 := strconv.ParseFloat(q.Get("lng"), 64)
	if err1 != nil || err2 != nil || validateLocation(&models.LocationInput{DeviceID: "q", Latitude: lat, Longitude: lng}) != nil {
		writeError(w, http.StatusBadRequest, "lat and lng are required and must be valid coordinates")
		return
	}
	if h.Locations == nil {
		dbUnavailable(w)
		return
	}
	radius := float64(queryInt(r, "radius", 5000, 1, 100_000))
	locs, err := h.Locations.Nearby(r.Context(), lat, lng, radius, 100)
	if err != nil {
		h.Log.Error("nearby locations", "error", err)
		writeError(w, http.StatusInternalServerError, "could not query locations")
		return
	}
	writeJSON(w, http.StatusOK, locs)
}

// LocationHistory handles GET /api/locations/history/{deviceId}?sinceMinutes=60.
func (h *Handler) LocationHistory(w http.ResponseWriter, r *http.Request) {
	if h.Locations == nil {
		dbUnavailable(w)
		return
	}
	since := time.Now().Add(-time.Duration(queryInt(r, "sinceMinutes", 60, 1, 60*24*7)) * time.Minute)
	locs, err := h.Locations.History(r.Context(), r.PathValue("deviceId"), since, 2000)
	if err != nil {
		h.Log.Error("location history", "error", err)
		writeError(w, http.StatusInternalServerError, "could not load history")
		return
	}
	writeJSON(w, http.StatusOK, locs)
}

// queryInt parses an int query param, clamped to [min,max], with a default.
func queryInt(r *http.Request, key string, def, min, max int) int {
	n, err := strconv.Atoi(r.URL.Query().Get(key))
	if err != nil {
		return def
	}
	return int(math.Max(float64(min), math.Min(float64(max), float64(n))))
}
