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
Open http://localhost:4200:
- **Home**: branded landing page
- **Register / Login** → **Map** (share your location, see everyone live) and **Chat** (rooms, live messages)
- **Status** (`/status`): app info, MongoDB status, live WebSocket clients, endpoint list
- Demo users: `node scripts/seed-users.mjs` → alice / bob / charlie / diana `@demo.dev`, password `Demo@1234`

Tip: open two browsers (or one normal + one private window) with two users to see real-time updates.
Set `JWT_SECRET` in `.env` (`openssl rand -hex 32`) so logins survive backend restarts.

Testing on an Android phone over USB: see [13-capacitor-android.md](13-capacitor-android.md).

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

**Backend** (needs Go 1.27+):
```bash
cd backend
# bash:       set -a; source ../.env; set +a
# PowerShell: Get-Content ..\.env | ? {$_ -match '^\w+='} | % { $k,$v = $_ -split '=',2; Set-Item "env:$k" $v }
go run ./cmd/api
```

**Frontend** (needs Node 18 or 20; Angular 17 does not support newer Node):
```bash
cd frontend
npm install
npm start            # ng serve on :4200, proxies /api and /ws → localhost:8080 (proxy.conf.json)
```

## Tests
```bash
# Go tests (with local Go)
cd backend && go test ./...
# ...or without local Go
docker run --rm -v "$PWD/backend:/src" -w /src golang:1.27 go test -race ./...
```

## Troubleshooting
| Symptom | Fix |
|---|---|
| Dashboard: "Could not reach the backend" | `docker compose ps`: is backend healthy? Check `docker compose logs backend` |
| MongoDB "Not configured" | `.env` missing or `MONGODB_URI` empty |
| MongoDB "Unreachable" / server selection timeout | Atlas Network Access: allow your IP |
| `authentication failed` | Wrong DB user/password; URL-encode special characters |
| Port already in use | Set `FRONTEND_PORT` / `BACKEND_PORT` in `.env` |
| Logged out after every backend restart | Set `JWT_SECRET` in `.env` |
| Toolbar dot stays amber | WebSocket can't connect: check `docker compose logs backend`, token expired → log in again |
| Map shows no tiles | Needs internet (OpenStreetMap tiles) |
| "User denied Geolocation" | Browser site settings → allow location; must be https or localhost |
