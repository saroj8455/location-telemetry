# 10 · Feature: real-time GPS tracking + chat (plan, phases, status)

Branch: `feature/realtime-tracking-chat` · Started 2026-12-11

## Goal
Live GPS location tracking and instant chat. Go backend + MongoDB Atlas,
Angular + Capacitor frontend, testable on a real Android phone (Pixel 6a over USB).

## Feasibility notes (decided before building)
| Topic | Problem | Decision |
|---|---|---|
| WebSocket library | Original spec link was truncated | `gorilla/websocket` (most used, interview-standard) |
| Background GPS | `@capacitor/geolocation` stops when the app is backgrounded | `@capacitor-community/background-geolocation` (Android foreground service) + HTTP ping fallback via `CapacitorHttp` |
| WS auth | Browsers can't set headers on `new WebSocket()` | JWT in `?token=` query, verified **before** the upgrade |
| Geo index | 2dsphere needs GeoJSON, not lat/lng fields | Store both: `latitude/longitude` + `location: {type:"Point", coordinates:[lng,lat]}` |
| Latest position | Aggregating "latest per device" over history is slow | Separate `device_status` collection, upserted per fix |
| Retention | Telemetry grows unbounded | TTL index on `locations.timestamp` (`LOCATION_TTL_DAYS`, default 7) |
| Scaling | In-memory hub = single instance | Documented (Redis pub/sub / change streams), not built |
| Phone → PC API | Capacitor intercepts `localhost` requests | Mobile build uses `http://127.0.0.1:4200` + `adb reverse` |
| DB name | Spec said `pulse_connect` | Kept `location_telemetry` (configurable via `MONGODB_DATABASE`) |
| Go version | Spec: latest stable | Go 1.27 |
| Capacitor version | Must match local JDK 21 / SDK 35 | Capacitor 7 |

## Phases
| # | Phase | Status | Key files |
|---|---|---|---|
| 1 | Backend foundation: models, middleware pkg, repositories, indexes, origins | ✅ | `internal/{models,middleware,repository}`, `database/indexes.go`, `config` |
| 2 | Auth: register / login / me, bcrypt, JWT, RequireAuth | ✅ | `internal/auth`, `handlers/auth.go`, `middleware/auth.go` |
| 3 | WebSocket hub: channels, rooms, watchers, ping/pong, CheckOrigin | ✅ | `internal/hub`, `handlers/ws.go` |
| 4 | REST around the hub: history, rooms, location ping, latest / nearby / history | ✅ | `handlers/messages.go`, `handlers/locations.go`, `router.go` |
| 5 | Frontend services: Auth, Socket (backoff), Location (WS/HTTP switch) | ✅ | `core/services/*` |
| 6 | Frontend pages: login, register, chat, live map (Leaflet) | ✅ | `features/{auth,chat,tracker}` |
| 7 | Capacitor 7 Android: plugins, permissions, mobile env, run script | ✅ | `capacitor.config.ts`, `android/`, `scripts/android-run.ps1` |
| 8 | Docker + deploy: nginx `/ws` upgrade, Makefile, Ubuntu nginx (SSL) + systemd | ✅ | `frontend/nginx.conf`, `backend/Makefile`, `deploy/` |
| 9 | Docs + tests | ✅ | `docs/10-14`, `*_test.go` |
| 10 | **Real-device test on Pixel 6a** | ⏳ next | `npm run android:run` |

## Verification done
- `go vet` + `go test -race ./...`: auth, middleware, hub (concurrency), handlers incl. a
  real two-client WebSocket end-to-end test.
- Live against Atlas through nginx: register/login, chat broadcast, WS location, HTTP ping broadcast
  to watchers, history, 2dsphere `nearby`, bad-token rejection, CheckOrigin (evil origin 403, app origins 101).
- `ng build` (web + mobile), `gradlew assembleDebug` → `app-debug.apk`.

## Backlog / ideas
- Rate limiting per user (token bucket) on WS events and `/location/ping`.
- Redis pub/sub so several backend replicas share the hub.
- Refresh tokens, logout-everywhere (token version in DB).
- Room membership / private rooms; per-user location visibility (only friends/teams).
- Offline queue: buffer fixes while offline and send in batch.
- Frontend unit tests (Jest) + Playwright e2e; GitHub Actions CI.
- iOS (`npx cap add ios`, needs macOS + Xcode).
