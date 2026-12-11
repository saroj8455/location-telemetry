# 09 · Interview Q&A (based on this project)

## Architecture
**Q: Walk me through what happens when the dashboard loads.**
A: nginx serves the SPA. Angular bootstraps and lazy-loads the dashboard, which calls `/api/summary` (relative).
nginx proxies it to `backend:8080`. The Go middleware chain runs, the handler pings Mongo, and JSON comes back. A signal update re-renders the view.
(See [01-architecture.md](01-architecture.md).)

**Q: Why put a reverse proxy in front of the API?**
A: Same origin removes CORS, gives one public port and a single place for TLS, gzip and caching. The backend stays private on the Docker network.

**Q: How would you scale this?**
A: The API is stateless, so run N replicas behind a load balancer. Mongo's connection pool is per replica, so watch total connections against the Atlas tier limit. Serve static assets from a CDN.

## Go
**Q: Why one Mongo client instead of one per request?**
A: The client manages a pool and is goroutine-safe. Per-request clients redo DNS, TLS handshake and auth every time, and exhaust connections.

**Q: How does graceful shutdown work?**
A: `signal.NotifyContext` catches SIGTERM. `srv.Shutdown(ctx)` stops accepting connections and waits for in-flight requests until the timeout, then we disconnect Mongo.

**Q: What does `context.Context` give you?**
A: Cancellation, deadlines and request-scoped values that propagate through call chains. If the client disconnects, `r.Context()` is cancelled and the DB call aborts.

**Q: Why `internal/`?**
A: The compiler forbids importing it from outside the module. It enforces encapsulation.

**Q: Why set server timeouts?**
A: The default `http.Server` has none. Slow clients (slowloris) can hold connections and goroutines forever.

**Q: How do you write middleware in Go?**
A: `func(next http.Handler) http.Handler` that returns `http.HandlerFunc` and calls `next.ServeHTTP` (see `router.go`).

**Q: How did you test handlers?**
A: `httptest.NewRecorder` plus a direct handler call, with dependencies injected through the `Handler` struct (Mongo is nil in tests).

## Angular
**Q: Standalone components vs NgModules?**
A: Standalone components declare their own `imports`. There is no module indirection, lazy loading per component is simpler, and tree-shaking is better. They are the default since Angular 17.

**Q: What are signals, and how do they differ from RxJS?**
A: Signals are synchronous reactive values (`signal()`, `computed()`, `effect()`) with fine-grained change tracking. RxJS models async streams over time (HTTP, events). We use RxJS for the HTTP call and a signal for the resulting state.

**Q: `@if` vs `*ngIf`?**
A: `@if` is built-in control flow from Angular 17. It needs no import, narrows types better and runs faster. `@for` requires `track`.

**Q: Why put HTTP calls in a service?**
A: Single responsibility: you can mock it in tests, reuse it, and keep URL knowledge in one place.

**Q: What does an interceptor do?**
A: It hooks into every HTTP request and response: auth headers, logging, error handling, retries. Ours is a functional `HttpInterceptorFn`.

**Q: Why not include full Bootstrap with Material?**
A: Bootstrap's reboot and component CSS override Material styles. We take only the grid and utilities.

## Docker
**Q: What's a multi-stage build?**
A: One stage compiles with the full toolchain, and the final stage copies only the artifact. You get small, secure images.

**Q: Why distroless?**
A: There is no shell or package manager, so there is little an attacker can use. It is small and non-root. The downside is no shell for debugging, which we solve with the built-in healthcheck.

**Q: What does `depends_on: condition: service_healthy` do?**
A: It delays starting a service until the dependency's healthcheck passes. Plain `depends_on` only waits for the container to start.

**Q: How are secrets handled?**
A: Root `.env` (git-ignored) goes to `env_file`, which becomes container env. `.dockerignore` keeps `.env` out of images. In production, use a secret manager.

## MongoDB
**Q: What does `mongodb+srv` mean?**
A: The driver does a DNS SRV lookup to find the replica-set hosts. TLS is enabled by default.

**Q: Which index for "latest location of device X"?**
A: A compound `{deviceId: 1, recordedAt: -1}`. Add `2dsphere` on the GeoJSON location for geo queries.

**Q: Why might a time-series collection fit here?**
A: Telemetry is append-only and time-ordered. Time-series collections store it compactly and speed up time-range queries.

**Q: What does `w=majority` mean?**
A: A write is acknowledged only after a majority of replica-set members have it, so it survives a primary failover.

## Real-time (WebSockets)
**Q: WebSocket vs SSE vs long polling?**
A: WebSocket is full duplex over one TCP connection, good for chat and two-way telemetry. SSE is server→client only over HTTP,
with auto-reconnect built in. Long polling is a fallback that holds one request per message.

**Q: How does your hub avoid race conditions?**
A: A single goroutine owns the maps of clients, rooms and watchers. Other goroutines send commands over channels.
Each connection has exactly one writer goroutine (gorilla allows one concurrent writer). Tests run with `-race`.

**Q: What happens with a slow client?**
A: Its buffered `send` channel fills up. The hub does a non-blocking send; if it fails, the hub drops the client instead of
blocking every other user (backpressure). The client reconnects.

**Q: How do you detect dead connections (phone loses signal)?**
A: Server pings every 54 s and the read deadline is 60 s, extended on each pong. No pong means the read fails, and we unregister.

**Q: How do you authenticate a WebSocket?**
A: JWT in the query string, verified before `Upgrade` (401 otherwise), plus `CheckOrigin`, because CORS doesn't apply to
WebSockets. Without it, a malicious site could open a socket with the victim's cookies (CSWSH).

**Q: How would you scale the hub horizontally?**
A: Redis pub/sub (or NATS / MongoDB change streams): each instance publishes events and relays received ones to its local clients.

**Q: Client reconnection strategy?**
A: Exponential backoff with jitter (1s→30s cap) so thousands of clients don't reconnect at the same instant after a deploy.
After reconnect, re-send room joins and subscriptions, because server-side state is per connection.

## Auth
**Q: Why bcrypt and not SHA-256?**
A: SHA is fast, which is bad for passwords. bcrypt is slow, salted and has a tunable cost, so brute-forcing is expensive.

**Q: JWT pitfalls?**
A: Not pinning the algorithm (`alg: none`), no expiry, storing secrets in the payload (it's only base64), and inability to
revoke (use short TTL + refresh tokens).

**Q: Where do you store the token in the frontend, and what's the risk?**
A: localStorage, which is simple and works in Capacitor, but it is readable by XSS. The alternative is an httpOnly cookie plus CSRF
protection. We only attach the token to our own API origin.

## Geo / MongoDB
**Q: Why GeoJSON `[lng, lat]`?**
A: GeoJSON follows x,y order (longitude first). The 2dsphere index requires GeoJSON. Swapping them is the #1 geo bug, and we test it.

**Q: How do you get the latest location of every device efficiently?**
A: Maintain a `device_status` document per device (upsert on every fix) with a unique index on deviceId, instead of
aggregating over history.

**Q: How do you keep telemetry storage bounded?**
A: A TTL index on `timestamp`; MongoDB deletes expired docs in the background (about every 60 s).

## Mobile / Capacitor
**Q: Why does background location need a foreground service?**
A: Android limits background location for battery and privacy. A foreground service with a visible notification is the
sanctioned way to keep receiving GPS while the app isn't visible.

**Q: Why switch to HTTP when backgrounded?**
A: The WebView's WebSocket is suspended or throttled in the background. A native HTTP call (`CapacitorHttp`) from the plugin
callback still goes out, and the server broadcasts it over the hub, so watchers still see live movement.

**Q: How do you test a mobile app against a local backend?**
A: `adb reverse tcp:4200 tcp:4200` maps the phone's loopback port to the PC. Debug the WebView with `chrome://inspect`.
