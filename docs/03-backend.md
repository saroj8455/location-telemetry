# 03 · Backend (Go)

## Layout (the standard Go project layout)
```
backend/
├── cmd/server/main.go        # main package: wiring only, no business logic
├── internal/                 # "internal" = cannot be imported by other modules (compiler-enforced)
│   ├── config/config.go      # env vars → Config struct
│   ├── database/mongo.go     # Mongo client: Connect / Ping / Close
│   ├── handlers/             # HTTP handlers + JSON response types + tests
│   └── router/router.go      # routes + middleware
├── go.mod / go.sum           # module definition + dependency checksums
└── Dockerfile
```
`cmd/` holds binaries and `internal/` holds private packages. Wiring happens in `main`; logic lives in packages.

## Startup sequence (`cmd/server/main.go`)
1. `config.Load()` reads env vars (12-factor) and applies defaults.
2. `signal.NotifyContext` creates a context that is cancelled on Ctrl-C / `docker stop` (SIGTERM).
3. `database.Connect` with a 10 s timeout and a **ping** to verify. On failure: log it and continue (degraded mode).
4. Build `handlers.Handler` with its dependencies (config, mongo, logger) injected.
5. `http.Server` with explicit timeouts (prevents slowloris attacks and leaked goroutines).
6. `ListenAndServe` in a goroutine; main blocks on `<-ctx.Done()`.
7. `srv.Shutdown(ctx)` stops accepting new connections, waits for in-flight requests, then disconnects Mongo.

## Routing without a framework
Go 1.22 added method and wildcard patterns to the standard `http.ServeMux`:
```go
mux.HandleFunc("GET /api/summary", h.Summary)
mux.HandleFunc("GET /api/devices/{id}", h.GetDevice) // r.PathValue("id")
```
This covers most of what gin or chi offered for routing, with zero dependencies.

## Middleware
A middleware is `func(http.Handler) http.Handler`. Ours wrap each other:
```
recoverer( logging( cors( mux ) ) )
```
- **recoverer** turns a panic into a 500 instead of crashing the process.
- **logging** records structured logs (method, path, status, duration) through `log/slog` JSON.
- **cors** is only needed when the UI runs on another origin (ng serve); in Docker nginx makes it same-origin.

## MongoDB access
- **One `*mongo.Client` per process.** It is goroutine-safe and owns a connection **pool** (`SetMaxPoolSize(50)`).
  Creating a client per request is a classic mistake: slow TLS handshakes and connection exhaustion.
- `ServerAPI(Version1)` (Stable API) means Atlas version upgrades won't change driver behaviour.
- Every DB call takes a `context.Context` with a timeout, so a slow DB can't hang a request forever.

Next step (planned): a repository layer:
```go
type LocationRepo struct{ col *mongo.Collection }
func NewLocationRepo(m *database.Mongo) *LocationRepo { return &LocationRepo{m.DB.Collection("locations")} }
func (r *LocationRepo) Insert(ctx context.Context, p LocationPoint) error { _, err := r.col.InsertOne(ctx, p); return err }
```

## Healthcheck trick
The runtime image is distroless (no shell, curl or wget). The binary checks itself:
`/server -healthcheck` GETs `/api/health` and exits 0 or 1. Docker uses that as `HEALTHCHECK`.

## Testing
`handlers_test.go` uses `net/http/httptest`: create a `ResponseRecorder`, call the handler
directly, then assert on status and JSON. No real server and no DB are needed, because the handler gets `nil` Mongo.
```bash
go test ./... -v
```

## Adding an endpoint (checklist)
1. Handler method in `internal/handlers`.
2. `mux.HandleFunc("METHOD /api/...", h.X)` in `router.go`.
3. Add to `handlers.Endpoints` (it then shows on the dashboard automatically).
4. Test in `*_test.go`.
5. Mirror the response type in `frontend/src/app/core/models`.
6. Document it in [07-api-reference.md](07-api-reference.md).
