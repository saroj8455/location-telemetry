# 08 · Architecture Decision Records (ADR)

Short records of *why* things are the way they are. Add a new ADR for every significant choice.

---
### ADR-001: Go standard library instead of Gin/Echo
**Context:** We need routing, JSON and middleware.
**Decision:** `net/http` with Go 1.22 pattern routing and hand-written middleware.
**Why:** Zero deps, stable API, and it shows an understanding of fundamentals. Go 1.22 closed the routing gap.
**Trade-off:** We write small helpers (JSON writer, CORS) ourselves. We can switch to chi later (it is `net/http`-compatible).

### ADR-002: MongoDB Atlas, not a Mongo container
**Context:** We need a database for dev and prod.
**Decision:** Managed Atlas, with the URI injected via root `.env`.
**Why:** Same DB engine and config in all environments, managed backups and replication, free tier.
**Trade-off:** Requires internet access and IP allow-listing; local dev depends on the cloud.

### ADR-003: Backend starts in degraded mode without DB
**Decision:** A DB connection failure is logged, not fatal. `/api/summary` reports it.
**Why:** Easier debugging (the UI shows the reason), no crash loops, and the healthcheck stays meaningful for the HTTP layer.
**Trade-off:** We'll need a separate **readiness** check once endpoints depend on the DB.

### ADR-004: Material for components, Bootstrap only for grid/utilities
**Decision:** Load `bootstrap-grid.min.css` + `bootstrap-utilities.min.css`; do not load Bootstrap's full CSS or JS.
**Why:** Material gives accessible, themed components. Bootstrap utilities give fast layout. Loading both full
CSS frameworks causes style conflicts (reboot, `.btn`, `.card`).

### ADR-005: nginx reverse proxy and relative `/api` URL
**Decision:** The frontend container serves the SPA and proxies `/api` to the backend.
**Why:** Same origin means no CORS in production, one public port, and the same build artifact works in any environment.

### ADR-006: Distroless, non-root backend image
**Why:** Minimal attack surface and small image. The healthcheck is built into the binary because there is no curl.

### ADR-007: Angular 17 standalone + signals
**Why:** This is the current Angular direction: less boilerplate, lazy components, and a path to zoneless.

---
## Real-time feature (2026-12-11)

### ADR-008: gorilla/websocket with a channel-owned hub
**Decision:** One goroutine (`Hub.Run`) owns all connection maps; everything else uses channels. One writer goroutine per connection.
**Why:** No locks or data races (verified by `go test -race`). This is the canonical Go pattern and well known in interviews.
**Trade-off:** State is in memory, so multi-instance needs Redis pub/sub (documented in 11).

### ADR-009: JWT (HS256, stateless) + bcrypt
**Why:** No session store, and it works the same for browser, Capacitor app and WebSocket. bcrypt is the standard password KDF.
**Trade-off:** No per-token revocation before expiry (72 h default). Refresh tokens are backlog.

### ADR-010: WebSocket auth via `?token=` verified before upgrade
**Why:** Browsers can't send headers on `new WebSocket()`. Verifying before the upgrade means no socket opens for anonymous clients.
**Trade-off:** Tokens can appear in access logs. Mitigations are in 12.

### ADR-011: Persist first, then broadcast
**Why:** Clients never see messages/locations that failed to save; history and live views stay consistent.

### ADR-012: `device_status` collection + TTL on raw `locations`
**Why:** "Latest per device" becomes an indexed read instead of an aggregation; history storage is bounded automatically.

### ADR-013: Location transport = WebSocket in foreground, HTTP ping in background
**Why:** WS is instant and cheap, but Android suspends WebViews in the background. `CapacitorHttp` (native) keeps working.
The same `recordLocation` path broadcasts both, so viewers can't tell the difference (except `source`).

### ADR-014: Capacitor 7 + community background-geolocation plugin
**Why:** Capacitor 7 matches the installed JDK 21 / SDK 35. The official geolocation plugin has no background mode;
the community plugin runs a location foreground service (the Android-sanctioned way).

### ADR-015: Mobile dev networking via `adb reverse` to 127.0.0.1
**Why:** No firewall changes, works on any network, and the phone sees the PC's nginx as local. `127.0.0.1` rather than `localhost`
because Capacitor's local server intercepts `localhost` requests regardless of port.

### ADR-016: Leaflet + OpenStreetMap
**Why:** Free, no API key, small, and works offline-tolerant. Created outside Angular's zone for performance.
**Trade-off:** OSM tile usage policy limits heavy production use. Switch to a paid tile provider (MapTiler, Mapbox) at scale.
