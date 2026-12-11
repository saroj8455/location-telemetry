# 07 · API reference

Base URL: `http://localhost:8080/api` (direct) or `http://localhost:4200/api` (through nginx).
All responses are `application/json`.

## GET /api/hello
```json
{ "message": "Hello, World from Go!" }
```

## GET /api/health
Liveness probe used by the Docker healthcheck. It does not touch the DB.
```json
{ "status": "ok" }
```

## GET /api/summary
API overview plus a live DB check.
```json
{
  "message": "Hello, World! The Go backend is up and talking to Angular.",
  "app": "Location Telemetry API",
  "version": "0.1.0",
  "environment": "development",
  "goVersion": "go1.22.12",
  "serverTime": "2026-12-11T10:00:00Z",
  "uptimeSeconds": 42,
  "database": {
    "configured": true,
    "connected": true,
    "name": "location_telemetry",
    "latencyMs": 23.4
  },
  "endpoints": [
    { "method": "GET", "path": "/api/hello",   "description": "Hello world greeting" },
    { "method": "GET", "path": "/api/health",  "description": "Liveness probe" },
    { "method": "GET", "path": "/api/summary", "description": "API summary incl. database status" }
  ]
}
```
`database.error` is present when not configured or unreachable; `latencyMs` appears only when connected.

### Try it
```bash
curl http://localhost:8080/api/summary
```
```powershell
Invoke-RestMethod http://localhost:8080/api/summary
```
