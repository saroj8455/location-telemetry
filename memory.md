# memory.md: project state and hand-off log

> Living file. Update it at the end of every work session so the next person/agent
> can continue immediately. Newest entries at the top of the Task log.

## Current status
- Scaffold complete and building: Angular 17 + Material + Bootstrap (grid/utilities) frontend,
  Go 1.22 backend, MongoDB Atlas via `MONGODB_URI` in root `.env`, Docker Compose one-command run.
- Endpoints: `GET /api/hello`, `GET /api/health`, `GET /api/summary` (includes live DB ping).
- Frontend: single Dashboard page rendering `/api/summary` (cards + endpoints table).
- Backend unit tests: `internal/handlers/handlers_test.go` (pass).

## Next steps (suggested backlog)
1. Define the telemetry domain: `Device`, `LocationPoint {deviceId, lat, lng, speed, heading, recordedAt}`.
2. Add `internal/repository/location.go` + `POST /api/locations`, `GET /api/locations?deviceId=`.
3. Create Mongo indexes on startup (`deviceId + recordedAt`, `2dsphere` on location).
4. Frontend: locations list page (MatTable + paginator), later a map (Leaflet).
5. Add request validation + consistent error JSON `{error, code}`.
6. Add frontend unit tests (Karma/Jest) and a GitHub Actions CI (go test + ng build + docker build).
7. Auth (JWT) when write endpoints exist.

## Known gotchas
- Atlas: add your IP (or 0.0.0.0/0 for dev) to **Network Access**, else ping times out.
- Special chars in the Atlas password must be URL-encoded in `MONGODB_URI`.
- Local Node v26 is not supported by Angular 17: use Docker or Node 20.
- Only Bootstrap grid/utilities CSS is loaded; `btn`, `card` etc. classes from Bootstrap do NOT exist here (use Material).

## Task log
- **2026-12-11**: Root `.env` configured with Atlas URI; verified `/api/summary` reports `connected: true` (~100 ms ping).
- **2026-12-11**: Initial scaffold created (backend, frontend, Docker, docs, AGENT.md/CLAUDE.md/memory.md).
  Verified: `go vet` + `go test` pass, `docker compose build` succeeds.
