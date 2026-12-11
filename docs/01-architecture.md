# 01 · Architecture

## Big picture

```
┌──────────────────┐                         ┌─────────────────────────────┐
│ Browser (SPA)    │  http://localhost:4200   │ frontend container          │
│ Android app      │ ───────────────────────► │ nginx :80                   │
│ (Capacitor,      │   REST + WebSocket       │  /      → static Angular    │
│  via adb reverse)│ ◄─────────────────────── │  /api/* → proxy ──┐         │
└──────────────────┘                          │  /ws    → proxy ──┤ Upgrade │
                                              └───────────────────┼─────────┘
                                                                  │ Docker network (DNS "backend")
                                              ┌───────────────────▼─────────┐
                                              │ backend container (Go :8080) │
                                              │  REST handlers               │
                                              │  JWT middleware              │
                                              │  WebSocket hub (in memory)   │
                                              └───────────────────┬─────────┘
                                                                  │ TLS (mongodb+srv://)
                                              ┌───────────────────▼─────────┐
                                              │ MongoDB Atlas                │
                                              │ users · messages · locations │
                                              │ device_status                │
                                              └──────────────────────────────┘
```

Three tiers:
1. **Presentation**: Angular 17 SPA (web) plus the same build wrapped by Capacitor (Android).
2. **Application**: Go HTTP + WebSocket server. REST is stateless; the WebSocket hub holds
   in-memory connection state (see scaling notes in [11](11-websocket-hub.md)).
3. **Data**: MongoDB Atlas (managed, outside Docker).

## Flow 1: REST (dashboard / history)
1. Browser loads the SPA from nginx; the router lazy-loads the page.
2. `ApiService` → `HttpClient.get('/api/...')`. `authInterceptor` adds `Authorization: Bearer <jwt>`.
3. nginx proxies `/api/` → `backend:8080`.
4. Go middleware: `Recoverer → Logging → CORS → ServeMux` → `RequireAuth` (protected routes) → handler.
5. Handler → repository → MongoDB → JSON back.

## Flow 2: real-time chat
1. After login, `SocketService` opens `ws(s)://<host>/ws?token=<jwt>`. nginx forwards the `Upgrade`.
2. Server verifies the JWT and Origin, upgrades, and registers the client in the hub.
3. Chat page sends `JOIN_ROOM`; the hub adds the client to that room.
4. `CHAT_MESSAGE` → handler saves to `messages` **then** `hub.BroadcastToRoom` → every member's socket.

## Flow 3: live location
1. Phone toggles "Share my location" → `LocationService` starts GPS (background service on Android).
2. Each fix: **foreground + socket connected** → WS `LOCATION_UPDATE`; **background** → `POST /api/location/ping`.
3. Both paths → `recordLocation`: save to `locations` (history, TTL) and upsert `device_status` (latest)
   → `hub.BroadcastToWatchers`.
4. Map pages sent `WATCH_LOCATIONS`, so they receive `LOCATION_UPDATE` and move the marker.

## Why this shape?
- **Same-origin via reverse proxy**: no CORS for the web app, one public port, TLS in one place.
- **Persist-then-broadcast**: clients only ever see data that is saved.
- **Two transports for location**: WebSocket is cheap and instant in the foreground; HTTP survives
  background suspension.
- **Degraded mode**: API boots without Atlas and reports why; DB routes return 503.

## Folder map
See the root [README](../README.md) and [AGENT.md §4](../AGENT.md).
