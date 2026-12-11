# Location Telemetry

Full-stack **real-time GPS tracking + chat**:
**Angular 17** (Material + Bootstrap grid/utilities) + **Capacitor 7 Android**, **Go 1.27** (net/http + gorilla/websocket),
**MongoDB Atlas**, all run with **one Docker command**.

```
browser / Android app ──► nginx (:4200) ──/api (REST, JWT)──► Go backend (:8080) ──► MongoDB Atlas
                                       └─/ws (WebSocket)───►   hub: chat rooms + live locations
```

## Features

- Register / login (bcrypt + JWT)
- Real-time chat rooms: history via REST, live messages via WebSocket
- Live map (Leaflet + OpenStreetMap): moving markers, "Share my location" toggle
- Android app with **background** location (foreground service), HTTP ping fallback when the socket is suspended
- Geo queries (2dsphere `nearby`), TTL-expiring history, latest-position-per-device
- Auto-reconnecting WebSocket (exponential backoff), Docker healthchecks, graceful shutdown

## Quick start

```bash
cp .env.example .env          # set MONGODB_URI (Atlas) and JWT_SECRET (openssl rand -hex 32)
docker compose up --build     # the one command
```

| URL                               | What                                              |
| --------------------------------- | ------------------------------------------------- |
| http://localhost:4200             | App: dashboard, register/login, **Map**, **Chat** |
| http://localhost:8080/api/summary | API summary JSON                                  |
| ws://localhost:4200/ws?token=…    | WebSocket (through nginx)                         |

Stop: `docker compose down`.

## Run on an Android phone (USB)

```powershell
docker compose up -d --build
cd frontend
npm install
npm run android:run     # build → install → adb reverse → launch
```

Full guide, with phone setup, test scenarios and debugging: [docs/13-capacitor-android.md](docs/13-capacitor-android.md).

## Backend commands

```bash
cd backend
make docker-test        # go vet + go test -race in Docker (no local Go needed)
make build-linux        # static Linux amd64 binary for Ubuntu
```

Deploy without Docker (systemd + nginx + TLS): [docs/14-deployment-ubuntu.md](docs/14-deployment-ubuntu.md).

## Repository map

```
.
├── backend/            Go API: cmd/api, internal/{config,models,database,repository,auth,middleware,hub,handlers,router}
├── frontend/           Angular 17 app, nginx.conf, capacitor.config.ts, android/, scripts/android-run.ps1
├── deploy/             Ubuntu: nginx.conf (SSL + WebSocket), systemd unit
├── docs/               Learning + interview documentation (start at docs/README.md)
├── docker-compose.yml  Orchestrates backend + frontend
├── .env.example        Template for root .env (Atlas URI, JWT secret, ports)
├── AGENT.md            Instructions for any AI coding agent
├── CLAUDE.md           Claude Code-specific instructions
└── memory.md           Running project state / task log, for resuming work
```

## Documentation

[docs/README.md](docs/README.md) covers architecture, the backend, the frontend, the WebSocket hub, JWT, Docker,
MongoDB (2dsphere/TTL), Capacitor, deployment, ADRs and interview Q&A.

Demo users (same password for all)
Username Email Password
alice alice@demo.dev Demo@1234
bob bob@demo.dev Demo@1234
charlie charlie@demo.dev Demo@1234
diana diana@demo.dev Demo@1234
