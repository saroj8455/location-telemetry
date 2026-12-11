# AGENT.md: guide for AI coding agents

Read this file first, then `memory.md` (current state and next tasks). Together they
should get you productive in under 2 minutes without re-exploring the repo.

## 1. What this project is
"Location Telemetry": a full-stack app that will collect and display location/telemetry data.
Current stage: **scaffold**. Backend returns hello-world + API summary; frontend shows it.

## 2. Stack (do not change without updating docs/08-decisions.md)
| Layer | Tech | Version |
|---|---|---|
| Frontend | Angular (standalone components, signals, new control flow `@if/@for`) | 17.3 |
| UI components | Angular Material (prebuilt `indigo-pink` theme) | 17.3 |
| Layout/spacing | Bootstrap **grid + utilities CSS only** (no Bootstrap components/JS) | 5.3 |
| Backend | Go, standard library `net/http` (1.22 method routing), `log/slog` | 1.22 |
| DB driver | `go.mongodb.org/mongo-driver` | v1.17 |
| Database | MongoDB **Atlas** (cloud, not a container) | — |
| Runtime | Docker Compose: `backend` (distroless) + `frontend` (nginx) | — |

## 3. How to run / verify
```bash
docker compose up --build            # whole stack, UI on :4200, API on :8080
docker compose build                 # build check
# Backend tests without local Go:
docker run --rm -v "$PWD/backend:/src" -w /src golang:1.22-alpine go test ./...
```
Local Go is **not installed** on the dev machine; use the golang Docker image for go commands.
Local Node is v26, which Angular 17 does **not** support; use the `node:20-alpine` image or nvm for Node 20.

## 4. Layout and where things go
```
backend/
  cmd/server/main.go            entrypoint: config → mongo → router → graceful shutdown
  internal/config/              env → Config struct (add new env vars here + .env.example)
  internal/database/            Mongo client wrapper (one pooled client for the app)
  internal/handlers/            HTTP handlers + response structs (JSON contract)
  internal/router/              routes + middleware (cors, logging, recover)
frontend/src/app/
  app.config.ts                 global providers (router, HttpClient, animations)
  app.routes.ts                 lazy routes (loadComponent)
  core/services/                HTTP services (only place that knows URLs)
  core/models/                  TS interfaces mirroring Go structs
  core/interceptors/            functional HTTP interceptors
  features/<feature>/           one folder per page/feature
frontend/nginx.conf             serves SPA + proxies /api → backend:8080
```

## 5. Conventions
- **New API endpoint**: handler in `internal/handlers` → route in `internal/router/router.go` →
  add to `handlers.Endpoints` → TS model in `core/models` → method in `core/services` → test in `*_test.go`.
- **New Mongo collection**: put a repository in `internal/repository/<name>.go` that takes `*database.Mongo`;
  handlers depend on the repository, not on the driver directly.
- Frontend: standalone components only, `inject()` over constructor DI, signals for component state,
  Material for components, Bootstrap classes (`row`, `col-*`, `d-flex`, `gap-*`, `mb-*`) for layout.
  Do not add the full `bootstrap.min.css` (it conflicts with Material).
- API base URL is always relative `/api` (nginx in Docker, `proxy.conf.json` in `ng serve`).
- Secrets live only in root `.env` (git-ignored). Document every new variable in `.env.example`.
- Backend must keep booting without Mongo (degraded mode): never `log.Fatal` on DB errors.

## 6. Documentation duty
Any change in behaviour, structure or stack: update the matching file in `docs/` **and**
append a line to `memory.md` (Task log + Next steps). Docs are the learning/interview material.

## 7. Session hand-off protocol
Before you stop (or when context is running low): update `memory.md` with what was done,
what is half-done (file + line), and the exact next step.
