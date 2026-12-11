# Location Telemetry

Full-stack starter: **Angular 17 + Angular Material + Bootstrap (grid/utilities)** frontend,
**Go 1.22** backend, **MongoDB Atlas** database, all run with **one Docker command**.

```
browser ──► frontend (nginx, :4200) ──/api──► backend (Go, :8080) ──► MongoDB Atlas (cloud)
```

## Quick start

```bash
cp .env.example .env          # then put your Atlas MONGODB_URI in .env
docker compose up --build     # the one command
```

| URL | What |
|---|---|
| http://localhost:4200 | Angular dashboard (calls the API) |
| http://localhost:8080/api/summary | API summary JSON |
| http://localhost:8080/api/hello | Hello world |
| http://localhost:8080/api/health | Health probe |

Stop: `docker compose down`.

No `.env` yet? The stack still starts; the dashboard shows MongoDB as *Not configured*.

## Repository map

```
.
├── backend/            Go API (cmd/server, internal/{config,database,handlers,router})
├── frontend/           Angular 17 standalone app + nginx.conf
├── docs/               Learning + interview documentation (start at docs/README.md)
├── docker-compose.yml  Orchestrates both services
├── .env.example        Template for the root .env (Atlas URI, ports)
├── AGENT.md            Instructions for any AI coding agent
├── CLAUDE.md           Claude Code-specific instructions
└── memory.md           Running project state / task log, for resuming work
```

## Documentation

See [docs/README.md](docs/README.md) for the full guide: architecture, backend, frontend,
Docker, MongoDB Atlas, local dev without Docker, and interview Q&A.
