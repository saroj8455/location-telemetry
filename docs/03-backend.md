# 03 · Backend (Go)

## Layout (the standard Go project layout)
```
backend/
├── cmd/api/main.go           # main package: wiring only (config → mongo → repos → JWT → hub → router)
├── internal/                 # "internal" = cannot be imported by other modules (compiler-enforced)
│   ├── config/               # env vars → Config struct (origins, JWT, TTL …)
│   ├── models/               # domain structs with bson + json tags (User, Message, Location, GeoPoint)
│   ├── database/             # Mongo client (Connect/Ping/Close) + EnsureIndexes
│   ├── repository/           # data access: users, messages, locations (+ device_status)
│   ├── auth/                 # bcrypt + JWT TokenManager
│   ├── middleware/           # Chain, CORS, Logging, Recoverer, RequireAuth (+ Identity in ctx)
│   ├── hub/                  # WebSocket hub + client pumps (no DB knowledge)
│   ├── handlers/             # REST + WS handlers, store interfaces, validation
│   └── router/               # routes → handlers, middleware chain
├── Makefile                  # build, build-linux (static), test-race, docker-test
└── Dockerfile
```
Layering: **router → middleware → handlers → (interfaces) → repository → MongoDB**. The hub sits
beside the handlers: handlers persist, then ask the hub to broadcast.

## Startup sequence (`cmd/api/main.go`)
1. `config.Load()` reads env vars (12-factor) and applies defaults.
2. `signal.NotifyContext` creates a context that is cancelled on Ctrl-C / `docker stop` (SIGTERM).
3. `database.Connect` with a 10 s timeout and a **ping** to verify, then `EnsureIndexes`. On failure: log it and continue (degraded mode, DB routes return 503).
3b. `auth.NewTokenManager(JWT_SECRET)`; `hub.New()` + `go hub.Run()`.
4. Build `handlers.Handler` with its dependencies (config, mongo, logger) injected.
5. `http.Server` with explicit timeouts (prevents slowloris attacks and leaked goroutines).
6. `ListenAndServe` in a goroutine; main blocks on `<-ctx.Done()`.
7. `srv.Shutdown(ctx)` stops accepting new connections and waits for in-flight requests. `hub.Stop()` closes WebSockets (Shutdown doesn't track hijacked connections), then Mongo disconnects.

## Routing without a framework
Go 1.22 added method and wildcard patterns to the standard `http.ServeMux`:
```go
mux.HandleFunc("GET /api/summary", h.Summary)
mux.HandleFunc("GET /api/devices/{id}", h.GetDevice) // r.PathValue("id")
```
This covers most of what gin or chi offered for routing, with zero dependencies.

## Middleware
A middleware is `func(http.Handler) http.Handler`. `middleware.Chain(mux, Recoverer, Logging, CORS)`
builds `Recoverer(Logging(CORS(mux)))`; protected routes add `RequireAuth` per route.
The logging wrapper implements `http.Hijacker`, so WebSocket upgrades still work through it.
- **recoverer** turns a panic into a 500 instead of crashing the process.
- **logging** records structured logs (method, path, status, duration) through `log/slog` JSON.
- **cors** is only needed when the UI runs on another origin (ng serve); in Docker nginx makes it same-origin.

## MongoDB access
- **One `*mongo.Client` per process.** It is goroutine-safe and owns a connection **pool** (`SetMaxPoolSize(50)`).
  Creating a client per request is a classic mistake: slow TLS handshakes and connection exhaustion.
- `ServerAPI(Version1)` (Stable API) means Atlas version upgrades won't change driver behaviour.
- Every DB call takes a `context.Context` with a timeout, so a slow DB can't hang a request forever.

### Repositories and interfaces
Handlers depend on small interfaces declared in `handlers/stores.go` (`UserStore`, `MessageStore`,
`LocationStore`). The `repository` package satisfies them implicitly. Tests plug in in-memory fakes,
so no database is needed to test handlers. "Accept interfaces, return structs."

Unique-index violations become `repository.ErrDuplicate` (→ HTTP 409), and "no documents" becomes
`ErrNotFound`, so handlers never import the Mongo driver.

## Healthcheck trick
The runtime image is distroless (no shell, curl or wget). The binary checks itself:
`/api -healthcheck` GETs `/api/health` and exits 0 or 1. Docker uses that as `HEALTHCHECK`.

## Testing
| Test file | Covers |
|---|---|
| `auth/auth_test.go` | bcrypt, JWT round-trip, wrong secret, expiry |
| `middleware/middleware_test.go` | RequireAuth (header + query token), CORS allow/deny |
| `hub/hub_test.go` | room isolation, watchers, unregister, concurrent broadcast (race-free) |
| `handlers/handlers_test.go` | register/login/validation/503, location ping, **real 2-client WebSocket e2e** via `httptest.NewServer` |

```bash
make docker-test           # vet + go test -race inside golang:1.27 (no local Go needed)
```

## Adding an endpoint (checklist)
1. Handler method in `internal/handlers`.
2. `mux.HandleFunc("METHOD /api/...", h.X)` in `router.go`.
3. Add to `handlers.Endpoints` (it then shows on the dashboard automatically). Protected? wrap with `auth(...)`.
4. Test in `*_test.go`.
5. Mirror the response type in `frontend/src/app/core/models`.
6. Document it in [07-api-reference.md](07-api-reference.md).
