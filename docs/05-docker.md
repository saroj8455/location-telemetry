# 05 · Docker

## One command
```bash
docker compose up --build
```
Compose builds 2 images, creates a private network, starts `backend`, waits until it is
**healthy**, then starts `frontend`.

## docker-compose.yml explained
| Key | Meaning |
|---|---|
| `name: location-telemetry` | Project name (prefix for containers, network) |
| `env_file: [{path: .env, required: false}]` | Inject root `.env` into the backend; tolerate absence |
| `ports: "${BACKEND_PORT:-8080}:8080"` | host:container, overridable from `.env` |
| `healthcheck` | Runs `/api -healthcheck` every 10 s |
| `depends_on: condition: service_healthy` | Frontend starts only after the API is healthy |
| `restart: unless-stopped` | Auto-restart on crash |

Services reach each other by **service name** (`http://backend:8080`) through Compose's built-in DNS.

## Multi-stage builds
Both Dockerfiles have a **build stage** (full toolchain) and a **runtime stage** (minimal).
Only the artifact is copied across, so the final image has no compilers and no source code.

**Backend**: `golang:1.27-alpine` → `distroless/static-debian12:nonroot`
- `CGO_ENABLED=0` gives a static binary with no libc needed.
- distroless contains CA certs (needed for TLS to Atlas) and nothing else: no shell, a ~10–20 MB image, small attack surface.
- Runs as **non-root**.

**Frontend**: `node:20-alpine` (`npm ci` + `ng build`) → `nginx:1.27-alpine`.

## Layer caching
```dockerfile
COPY go.mod go.sum ./      # (or package*.json)
RUN go mod download        # cached until dependencies change
COPY . .                   # source changes don't re-download deps
```

## nginx as reverse proxy (`frontend/nginx.conf`)
- `/api/` → `proxy_pass http://backend:8080`
- `/ws` → same backend, plus `proxy_http_version 1.1`, `Upgrade`/`Connection` headers (via a `map`) and 1 h read timeout. **Without these headers the WebSocket handshake fails.**
- `/` → `try_files $uri $uri/ /index.html`, the **SPA fallback**, so deep links like `/devices/42` work on refresh.
- Hashed assets get `Cache-Control: immutable` for 1 year; `index.html` gets `no-cache`.
- gzip for text assets.

## .dockerignore
Keeps `node_modules`, `dist`, and `.env` out of the build context. Builds are faster and secrets don't leak into images.

## Handy commands
```bash
docker compose ps                      # health status
docker compose logs -f                 # all logs
docker compose exec frontend sh        # shell into nginx container (backend has no shell: distroless)
docker compose down --rmi local        # stop and delete the built images
```
