# 02 · Getting started

## Prerequisites
- Docker Desktop (Compose v2.24+, for the `env_file.required` option)
- A MongoDB Atlas cluster (free M0 is fine). See [06-mongodb-atlas.md](06-mongodb-atlas.md)

## Run everything (one command)
```bash
cp .env.example .env              # Windows PowerShell: Copy-Item .env.example .env
# edit .env → set MONGODB_URI
docker compose up --build
```
Open http://localhost:4200. The dashboard shows the hello message, app info, MongoDB status and the endpoint list.

Useful commands:
| Command | Purpose |
|---|---|
| `docker compose up --build -d` | Run in background |
| `docker compose logs -f backend` | Follow backend logs (JSON via slog) |
| `docker compose ps` | Status + health |
| `docker compose down` | Stop and remove containers |
| `docker compose build --no-cache` | Full rebuild |

Changed `.env`? Run `docker compose up -d --force-recreate backend` (env is read at container start).

## Local development without Docker (hot reload)
Faster feedback while coding UI or Go.

**Backend** (needs Go 1.22+):
```bash
cd backend
# bash:       set -a; source ../.env; set +a
# PowerShell: Get-Content ..\.env | ? {$_ -match '^\w+='} | % { $k,$v = $_ -split '=',2; Set-Item "env:$k" $v }
go run ./cmd/server
```

**Frontend** (needs Node 18 or 20; Angular 17 does not support newer Node):
```bash
cd frontend
npm install
npm start            # ng serve on :4200, proxies /api → localhost:8080 (proxy.conf.json)
```

## Tests
```bash
# Go tests (with local Go)
cd backend && go test ./...
# ...or without local Go
docker run --rm -v "$PWD/backend:/src" -w /src golang:1.22-alpine go test ./...
```

## Troubleshooting
| Symptom | Fix |
|---|---|
| Dashboard: "Could not reach the backend" | `docker compose ps`: is backend healthy? Check `docker compose logs backend` |
| MongoDB "Not configured" | `.env` missing or `MONGODB_URI` empty |
| MongoDB "Unreachable" / server selection timeout | Atlas Network Access: allow your IP |
| `authentication failed` | Wrong DB user/password; URL-encode special characters |
| Port already in use | Set `FRONTEND_PORT` / `BACKEND_PORT` in `.env` |
