# 07 · API reference

Base URL: `http://localhost:8080/api` (direct) or `http://localhost:4200/api` (through nginx).
JSON everywhere. Errors are always `{"error": "message"}`.
🔒 = requires `Authorization: Bearer <token>`. Without MongoDB, DB-backed routes return **503**.

## Public

### GET /api/hello
`{ "message": "Hello, World from Go!" }`

### GET /api/health
Liveness probe (Docker healthcheck). It does not touch the DB. `{ "status": "ok" }`

### GET /api/summary
App info, live DB ping, number of connected WebSocket clients, and the endpoint list.
```json
{ "message": "...", "app": "Location Telemetry API", "version": "0.2.0", "environment": "development",
  "goVersion": "go1.27.5", "serverTime": "...", "uptimeSeconds": 42,
  "database": { "configured": true, "connected": true, "name": "location_telemetry", "latencyMs": 101.2 },
  "wsClients": 2, "endpoints": [ { "method": "GET", "path": "/api/hello", "description": "...", "auth": false } ] }
```

### POST /api/auth/register
```json
// request
{ "username": "alice", "email": "alice@example.com", "password": "password123" }
// 201
{ "token": "eyJ...", "expiresAt": "2026-12-14T10:00:00Z",
  "user": { "id": "6b1b...", "username": "alice", "email": "alice@example.com", "createdAt": "..." } }
```
400 validation (username `[a-zA-Z0-9_.-]{3,32}`, valid email, password 8–72) · 409 duplicate.

### POST /api/auth/login
`{ "email": "...", "password": "..." }` → 200 same shape as register · 401 `invalid email or password`.

## Protected 🔒

| Method | Path | Notes |
|---|---|---|
| GET | `/api/auth/me` | Current user |
| GET | `/api/rooms` | `["general","team","random", ...rooms with messages]` |
| GET | `/api/messages/{roomId}?limit=50&before=RFC3339` | Oldest-first page of messages older than `before`. roomId `[a-z0-9_-]{1,40}` |
| POST | `/api/location/ping` | Body = LocationInput → 201 saved Location, **also broadcast over WS** to watchers |
| GET | `/api/locations/latest?sinceMinutes=1440` | Latest fix per device (from `device_status`) |
| GET | `/api/locations/nearby?lat=&lng=&radius=5000` | Devices within radius metres, nearest first (`$nearSphere`, 2dsphere) |
| GET | `/api/locations/history/{deviceId}?sinceMinutes=60` | Track of one device (oldest first) |

**LocationInput**
```json
{ "deviceId": "android-1a2b3c4d", "latitude": 12.9716, "longitude": 77.5946, "accuracy": 8,
  "speed": 1.2, "heading": 90, "timestamp": "2026-12-11T10:00:00Z" }
```
Validation: lat ∈ [-90,90], lng ∈ [-180,180], accuracy ≥ 0, deviceId 1–64 chars. A future
`timestamp` is replaced by server time.

**Location (response / broadcast)**
```json
{ "id": "...", "deviceId": "android-1a2b3c4d", "userId": "...", "username": "alice",
  "latitude": 12.9716, "longitude": 77.5946, "accuracy": 8, "source": "http", "timestamp": "..." }
```

## WebSocket 🔒 `GET /ws?token=<jwt>`
Through nginx: `ws://localhost:4200/ws?token=...` (`wss://` in production).
Frames: `{"type": "...", "payload": {...}}`. See [11-websocket-hub.md](11-websocket-hub.md) for the full table.

```js
// client → server
{"type":"JOIN_ROOM","payload":{"roomId":"general"}}
{"type":"CHAT_MESSAGE","payload":{"roomId":"general","content":"hi"}}
{"type":"WATCH_LOCATIONS","payload":{"enabled":true}}
{"type":"LOCATION_UPDATE","payload":{"deviceId":"d1","latitude":12.97,"longitude":77.59,"accuracy":5}}
// server → client
{"type":"WELCOME","payload":{"userId":"...","username":"alice"}}
{"type":"CHAT_MESSAGE","payload":{"id":"...","roomId":"general","senderName":"alice","content":"hi","timestamp":"..."}}
{"type":"LOCATION_UPDATE","payload":{ ...Location }}
{"type":"ERROR","payload":{"message":"invalid roomId"}}
```

## Try it
```bash
TOKEN=$(curl -s -X POST localhost:8080/api/auth/register -H 'Content-Type: application/json' \
  -d '{"username":"demo1","email":"demo1@x.dev","password":"password123"}' | sed -E 's/.*"token":"([^"]+)".*/\1/')
curl -s localhost:8080/api/locations/latest -H "Authorization: Bearer $TOKEN"
curl -s -X POST localhost:8080/api/location/ping -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"deviceId":"curl","latitude":12.97,"longitude":77.59,"accuracy":10}'
```
```powershell
$t = (Invoke-RestMethod -Method Post localhost:8080/api/auth/login -ContentType 'application/json' -Body '{"email":"demo1@x.dev","password":"password123"}').token
Invoke-RestMethod localhost:8080/api/rooms -Headers @{ Authorization = "Bearer $t" }
```
