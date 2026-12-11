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
