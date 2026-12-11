# AGENT.md: guide for AI coding agents

Read this file first, then `memory.md` (current state and next tasks). Together they
should get you productive in under 2 minutes without re-exploring the repo.

## 1. What this project is
"Location Telemetry": real-time GPS tracking + chat. Users register/login (JWT), share
their location from a browser or the Android app (background capable), see everyone live
on a Leaflet map, and chat in rooms. Feature plan and status: `docs/10-realtime-feature-plan.md`.

## 2. Stack (do not change without an ADR in docs/08-decisions.md)
| Layer | Tech | Version |
|---|---|---|
| Frontend | Angular (standalone, signals, `@if/@for`, functional guards/interceptors) | 17.3 |
| UI | Angular Material (prebuilt `indigo-pink`) + Bootstrap **grid + utilities CSS only** | 17.3 / 5.3 |
| Map | Leaflet + OpenStreetMap tiles | 1.9 |
| Mobile | Capacitor (Android), plugins: geolocation, app, local-notifications, community background-geolocation 1.3.2 | 7.6 |
| Backend | Go stdlib `net/http` (1.22+ routing), `log/slog`, gorilla/websocket, golang-jwt v5, bcrypt | Go 1.27 |
| DB driver | `go.mongodb.org/mongo-driver` (v1 API) | v1.17 |
| Database | MongoDB **Atlas** (cloud, not a container), db `location_telemetry` | — |
| Runtime | Docker Compose: `backend` (distroless) + `frontend` (nginx, proxies `/api` + `/ws`) | — |

## 3. How to run / verify
```bash
docker compose up -d --build                    # whole stack, UI :4200, API :8080
cd backend && make docker-test                  # go vet + go test -race (golang:1.27 image)
cd frontend && npx ng build                     # web build check (local Node 26 works with a warning)
cd frontend && npm run android:run              # phone over USB (see docs/13)
```
Machine facts: **no local Go** (use Docker). **Node 26** locally: Angular 17 warns "unsupported" but builds.
Docker uses Node 20. **JAVA_HOME = JDK 17**, but Capacitor 7 needs **JDK 21**
(`C:\Program Files\Eclipse Adoptium\jdk-21*`); `scripts/android-run.ps1` sets it per process.
Android SDK in `%LOCALAPPDATA%\Android\Sdk` (platforms 34–37).

## 4. Layout and where things go
```
backend/
  cmd/api/main.go           wiring: config → mongo(+indexes) → repos → JWT → hub → router → graceful shutdown
  internal/config/          env → Config (add new vars here AND in .env.example)
  internal/models/          User, Message, Location(+GeoPoint), LocationInput
  internal/database/        Connect/Ping/Close, EnsureIndexes (collection names live here)
  internal/repository/      Mongo access only; returns ErrNotFound/ErrDuplicate
  internal/auth/            bcrypt, TokenManager (HS256, pinned alg)
  internal/middleware/      Chain, CORS, Logging (Hijacker-aware), Recoverer, RequireAuth, Identity
  internal/hub/             channel-owned hub + client read/write pumps; event type constants
  internal/handlers/        REST + WS handlers; store interfaces in stores.go; fakes in handlers_test.go
  internal/router/          all routes (keep handlers.Endpoints in sync)
frontend/src/app/
  core/config/api.config.ts API_BASE + wsUrl()
  core/models/              api-summary, auth, realtime (WsEvent discriminated union = WS contract)
  core/services/            api, auth (session signal), socket (RxJS webSocket + backoff), location (GPS → WS|HTTP)
  core/interceptors/        auth (Bearer + 401 logout), http-error
  core/guards/              authGuard, guestGuard
  features/                 dashboard, auth (login/register), chat, tracker (Leaflet)
frontend/environments/      environment.mobile.ts = absolute 127.0.0.1:4200 URLs for adb reverse
frontend/android/           Capacitor native project (committed; build/ ignored)
deploy/                     Ubuntu nginx (SSL+WS) + systemd unit
```

## 5. Conventions
- **New REST endpoint**: handler → route in `router.go` (wrap with `auth(...)` if protected) → add to
  `handlers.Endpoints` → test → TS model + `ApiService` method → `docs/07-api-reference.md`.
- **New WS event**: constant in `hub/hub.go` → case in `handlers/ws.go HandleEvent` → add to the `WsEvent` union
  in `realtime.model.ts` → docs/11 protocol table.
- Persist **then** broadcast. Handlers depend on interfaces (`stores.go`), never on the Mongo driver.
- Hub: only `Run()` touches maps; only `writePump` writes to a conn. Keep `go test -race` green.
- Backend must boot without Mongo: DB routes return 503, never `log.Fatal`.
- Frontend: standalone components, `inject()`, signals for state, `takeUntilDestroyed`, Material components,
  Bootstrap utility classes for layout (never full `bootstrap.min.css`). Capacitor/Leaflet callbacks:
  `zone.run` for UI state, `runOutsideAngular` for map work. Escape user text injected into Leaflet HTML.
- Secrets only in root `.env` (git-ignored). Never print `.env` contents.
- `*.bat` files keep CRLF (`.gitattributes`); everything else LF.

## 5b. Git workflow (user rule, 2026-12-11)
**Never commit or push directly.** Leave changes uncommitted, summarise them (`git status`), and wait for
the user to review and explicitly approve before committing.

## 6. Documentation duty
Any change in behaviour, structure or stack: update the matching file in `docs/` **and**
append to `memory.md` (Task log + Next steps). Docs are the learning/interview material: explain *why*.

## 7. Session hand-off protocol
Before you stop (or when context is running low): update `memory.md` with what was done,
what is half-done (file + line), and the exact next step.
