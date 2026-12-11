package handlers

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"github.com/location-telemetry/backend/internal/auth"
	"github.com/location-telemetry/backend/internal/config"
	"github.com/location-telemetry/backend/internal/hub"
	"github.com/location-telemetry/backend/internal/middleware"
	"github.com/location-telemetry/backend/internal/models"
	"github.com/location-telemetry/backend/internal/repository"
)

// ---------- in-memory fakes (satisfy the store interfaces) ----------

type fakeUsers struct {
	mu    sync.Mutex
	users []*models.User
}

func (f *fakeUsers) Create(_ context.Context, u *models.User) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, x := range f.users {
		if x.Email == u.Email || x.Username == u.Username {
			return repository.ErrDuplicate
		}
	}
	u.ID = primitive.NewObjectID()
	f.users = append(f.users, u)
	return nil
}
func (f *fakeUsers) FindByEmail(_ context.Context, e string) (*models.User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, x := range f.users {
		if x.Email == strings.ToLower(e) {
			return x, nil
		}
	}
	return nil, repository.ErrNotFound
}
func (f *fakeUsers) FindByID(_ context.Context, id string) (*models.User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, x := range f.users {
		if x.ID.Hex() == id {
			return x, nil
		}
	}
	return nil, repository.ErrNotFound
}

type fakeMessages struct {
	mu   sync.Mutex
	msgs []models.Message
}

func (f *fakeMessages) Insert(_ context.Context, m *models.Message) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	m.ID = primitive.NewObjectID()
	f.msgs = append(f.msgs, *m)
	return nil
}
func (f *fakeMessages) ListByRoom(_ context.Context, room string, _ time.Time, _ int64) ([]models.Message, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := []models.Message{}
	for _, m := range f.msgs {
		if m.RoomID == room {
			out = append(out, m)
		}
	}
	return out, nil
}
func (f *fakeMessages) Rooms(context.Context) ([]string, error) { return []string{"ops"}, nil }

type fakeLocations struct {
	mu   sync.Mutex
	locs []models.Location
}

func (f *fakeLocations) Insert(_ context.Context, l *models.Location) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.locs = append(f.locs, *l)
	return nil
}
func (f *fakeLocations) Latest(context.Context, time.Time) ([]models.Location, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]models.Location{}, f.locs...), nil
}
func (f *fakeLocations) Nearby(context.Context, float64, float64, float64, int64) ([]models.Location, error) {
	return nil, nil
}
func (f *fakeLocations) History(context.Context, string, time.Time, int64) ([]models.Location, error) {
	return nil, nil
}

// ---------- helpers ----------

func newTestHandler(t *testing.T, withDB bool) *Handler {
	t.Helper()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	tm, _ := auth.NewTokenManager("test", time.Hour)
	hb := hub.New(log)
	go hb.Run()
	t.Cleanup(hb.Stop)
	d := Deps{
		Config: config.Config{AppName: "test", MongoDatabase: "db", AllowedOrigins: config.DefaultOrigins},
		Log:    log, Tokens: tm, Hub: hb,
	}
	if withDB {
		d.Users, d.Messages, d.Locations = &fakeUsers{}, &fakeMessages{}, &fakeLocations{}
	}
	return New(d)
}

func do(h http.HandlerFunc, method, target, body string, id *middleware.Identity) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	if id != nil {
		req = req.WithContext(middleware.WithIdentity(req.Context(), *id))
	}
	rec := httptest.NewRecorder()
	h(rec, req)
	return rec
}

// ---------- tests ----------

func TestHello(t *testing.T) {
	rec := do(newTestHandler(t, false).Hello, "GET", "/api/hello", "", nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Hello") {
		t.Fatalf("got %d %s", rec.Code, rec.Body)
	}
}

func TestSummaryWithoutDatabase(t *testing.T) {
	rec := do(newTestHandler(t, false).Summary, "GET", "/api/summary", "", nil)
	var s Summary
	if err := json.Unmarshal(rec.Body.Bytes(), &s); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if s.Database.Configured || s.Database.Connected || len(s.Endpoints) != len(Endpoints) {
		t.Fatalf("unexpected summary %+v", s)
	}
}

func TestRegisterLoginFlow(t *testing.T) {
	h := newTestHandler(t, true)
	body := `{"username":"alice","email":"Alice@Example.com","password":"password123"}`

	rec := do(h.Register, "POST", "/api/auth/register", body, nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("register: %d %s", rec.Code, rec.Body)
	}
	var reg AuthResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &reg)
	if reg.Token == "" || reg.User.Email != "alice@example.com" {
		t.Fatalf("bad register response %+v", reg)
	}
	if strings.Contains(rec.Body.String(), "passwordHash") {
		t.Fatal("password hash leaked")
	}

	if rec := do(h.Register, "POST", "/", body, nil); rec.Code != http.StatusConflict {
		t.Fatalf("duplicate register: %d", rec.Code)
	}
	if rec := do(h.Login, "POST", "/", `{"email":"alice@example.com","password":"wrong-pass"}`, nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("wrong password: %d", rec.Code)
	}
	if rec := do(h.Login, "POST", "/", `{"email":"alice@example.com","password":"password123"}`, nil); rec.Code != http.StatusOK {
		t.Fatalf("login: %d %s", rec.Code, rec.Body)
	}
}

func TestRegisterValidationAndDegradedMode(t *testing.T) {
	h := newTestHandler(t, false)
	if rec := do(h.Register, "POST", "/", `{"username":"a","email":"x","password":"1"}`, nil); rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid input: %d", rec.Code)
	}
	ok := `{"username":"alice","email":"a@b.co","password":"password123"}`
	if rec := do(h.Register, "POST", "/", ok, nil); rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("no DB should give 503, got %d", rec.Code)
	}
}

func TestLocationPing(t *testing.T) {
	h := newTestHandler(t, true)
	id := &middleware.Identity{UserID: "u1", Username: "alice"}

	if rec := do(h.LocationPing, "POST", "/", `{"deviceId":"d1","latitude":200,"longitude":0}`, id); rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid latitude: %d", rec.Code)
	}
	rec := do(h.LocationPing, "POST", "/", `{"deviceId":"d1","latitude":12.97,"longitude":77.59,"accuracy":5}`, id)
	if rec.Code != http.StatusCreated {
		t.Fatalf("ping: %d %s", rec.Code, rec.Body)
	}
	var loc models.Location
	_ = json.Unmarshal(rec.Body.Bytes(), &loc)
	if loc.Username != "alice" || loc.Source != "http" {
		t.Fatalf("unexpected %+v", loc)
	}
	stored := h.Locations.(*fakeLocations).locs[0]
	if stored.Point.Coordinates[0] != 77.59 { // GeoJSON is [lng, lat]
		t.Fatalf("GeoJSON order wrong: %v", stored.Point.Coordinates)
	}
}

// TestWebSocketEndToEnd runs a real server and two WebSocket clients:
// chat goes to room members; an HTTP ping reaches location watchers.
func TestWebSocketEndToEnd(t *testing.T) {
	h := newTestHandler(t, true)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ws", h.ServeWS)
	mux.Handle("POST /api/location/ping", middleware.RequireAuth(h.Tokens)(http.HandlerFunc(h.LocationPing)))
	srv := httptest.NewServer(mux)
	defer srv.Close()

	dial := func(name string) *websocket.Conn {
		tok, _, _ := h.Tokens.Issue(name+"-id", name)
		url := "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws?token=" + tok
		c, _, err := websocket.DefaultDialer.Dial(url, nil)
		if err != nil {
			t.Fatalf("dial %s: %v", name, err)
		}
		t.Cleanup(func() { _ = c.Close() })
		expectType(t, c, hub.TypeWelcome)
		return c
	}

	// Unauthenticated upgrade is refused.
	if _, resp, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http")+"/ws", nil); err == nil || resp.StatusCode != http.StatusUnauthorized {
		t.Fatal("expected 401 without token")
	}

	alice, bob := dial("alice"), dial("bob")
	_ = bob.WriteJSON(map[string]any{"type": hub.TypeJoinRoom, "payload": map[string]string{"roomId": "general"}})
	_ = bob.WriteJSON(map[string]any{"type": hub.TypeWatchLocations, "payload": map[string]bool{"enabled": true}})
	time.Sleep(50 * time.Millisecond) // let the hub process the joins

	_ = alice.WriteJSON(map[string]any{"type": hub.TypeChatMessage, "payload": map[string]string{"roomId": "general", "content": "hello bob"}})
	ev := expectType(t, bob, hub.TypeChatMessage)
	var msg models.Message
	_ = json.Unmarshal(ev.Payload, &msg)
	if msg.Content != "hello bob" || msg.SenderName != "alice" {
		t.Fatalf("unexpected chat %+v", msg)
	}

	// HTTP fallback ping is broadcast over the WebSocket to watchers.
	tok, _, _ := h.Tokens.Issue("alice-id", "alice")
	req, _ := http.NewRequest("POST", srv.URL+"/api/location/ping", strings.NewReader(`{"deviceId":"phone","latitude":1,"longitude":2}`))
	req.Header.Set("Authorization", "Bearer "+tok)
	resp, err := http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != http.StatusCreated {
		t.Fatalf("ping failed: %v %v", err, resp)
	}
	expectType(t, bob, hub.TypeLocationUpdate)
}

func expectType(t *testing.T, c *websocket.Conn, typ string) hub.Event {
	t.Helper()
	_ = c.SetReadDeadline(time.Now().Add(2 * time.Second))
	for {
		var ev hub.Event
		if err := c.ReadJSON(&ev); err != nil {
			t.Fatalf("waiting for %s: %v", typ, err)
		}
		if ev.Type == typ {
			return ev
		}
	}
}
