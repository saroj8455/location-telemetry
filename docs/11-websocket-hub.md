# 11 · WebSockets and the hub

## Why WebSockets?
HTTP is request/response, so the server can't push. Options for real-time:

| Technique | How | Downside |
|---|---|---|
| Polling | Client asks every N s | Latency = N, wasted requests |
| Long polling | Server holds the request until data | One request per message, complex |
| SSE | Server → client stream over HTTP | One-directional |
| **WebSocket** | One TCP connection, full duplex, after an HTTP `Upgrade` | Stateful (harder to scale) |

Chat and live tracking need both directions with low latency, so WebSocket is the right tool.

## Handshake
```
GET /ws?token=eyJ... HTTP/1.1
Upgrade: websocket
Connection: Upgrade
Sec-WebSocket-Key: ...
Origin: http://localhost:4200

HTTP/1.1 101 Switching Protocols
```
Our server (`handlers/ws.go`):
1. Verifies the JWT from `?token=`. If invalid, it returns a plain **401** and never upgrades.
2. `CheckOrigin`: browsers do not apply CORS to WebSockets, so the server must reject foreign
   origins itself. This prevents **CSWSH** (cross-site WebSocket hijacking).
3. Upgrades, creates a `Client`, registers it with the hub, and sends `WELCOME`.

## Message protocol
Every frame is JSON: `{"type": "...", "payload": {...}}`

| Type | Direction | Payload |
|---|---|---|
| `JOIN_ROOM` / `LEAVE_ROOM` | c→s | `{roomId}` |
| `CHAT_MESSAGE` | c→s | `{roomId, content}` |
| `CHAT_MESSAGE` | s→c | saved `Message` (id, senderName, timestamp …) |
| `WATCH_LOCATIONS` | c→s | `{enabled}` |
| `LOCATION_UPDATE` | c→s | `{deviceId, latitude, longitude, accuracy, speed?, heading?, timestamp?}` |
| `LOCATION_UPDATE` | s→c | saved `Location` (username, source `ws`/`http` …) |
| `WELCOME` | s→c | `{userId, username}` |
| `ERROR` | s→c | `{message}` |

The frontend models this as a TypeScript **discriminated union** (`realtime.model.ts`).

## Hub design (`internal/hub`)
```
               ┌───────────── Hub.Run() (ONE goroutine owns all maps) ──────────────┐
 register ───► │ clients  map[*Client]bool                                          │
 unregister ─► │ rooms    map[room]map[*Client]bool                                  │
 join/leave ─► │ watchers map[*Client]bool                                           │
 watch ──────► │                                                                     │
 outbound ───► │ deliver(c, data): non-blocking send to c.send (slow client → drop) │
               └────────────────────────────────────────────────────────────────────┘
 per client:  readPump  (conn → JSON → EventHandler)      writePump (c.send → conn, pings)
```
- **"Don't communicate by sharing memory; share memory by communicating."** Only `Run` touches the
  maps, so no mutex is needed and there are no data races. `go test -race` proves it.
- **One writer per connection**: gorilla/websocket allows one concurrent writer, so only `writePump` writes.
  Anyone else who wants to send puts bytes into `c.send` through the hub.
- **Backpressure**: `c.send` is buffered (64). If it is full, the client is too slow, so the hub drops it
  instead of blocking everyone.
- **Keepalive**: the server pings every 54 s, and the read deadline is 60 s, extended on each pong.
  Dead connections (phone lost signal) are detected and cleaned up.
- **Limits**: 8 KB max frame and a 5 s DB timeout per event.
- **Separation**: the hub knows nothing about MongoDB. `handlers.HandleEvent` validates, **persists first**,
  then calls `hub.BroadcastToRoom` / `BroadcastToWatchers`. Clients never see unsaved data.

## HTTP fallback → WebSocket broadcast
`POST /api/location/ping` and the WS `LOCATION_UPDATE` share `recordLocation()`:
validate → insert into `locations` → upsert `device_status` → `hub.BroadcastToWatchers`.
So a phone in the background (no socket) still moves its marker live on everyone's map.

## Frontend: SocketService
- `webSocket()` from `rxjs/webSocket`. Frames sent before the socket opens are buffered.
- Reconnect: `retry({delay})` for errors plus `repeat({delay})` for clean closes, with exponential backoff
  `1s, 2s, 4s … 30s` plus random jitter (avoids a thundering herd after a server restart).
- After every (re)connect it re-sends `JOIN_ROOM` for each joined room and `WATCH_LOCATIONS`, because
  the server's state for the new connection is empty.
- Typed streams: `socket.on('CHAT_MESSAGE')`.
- Toolbar dot: grey = disconnected, amber = connecting, green = connected.

## Scaling beyond one instance
The hub lives in one process's memory. With 2+ backend replicas, users on different
instances wouldn't see each other. Options:
1. **Redis pub/sub**: each instance publishes broadcasts and subscribes to all.
2. **MongoDB change streams** on `messages` / `device_status`.
3. **Sticky sessions** alone are not enough, because rooms span instances.

## nginx
WebSockets need `proxy_http_version 1.1`, `Upgrade` and `Connection` headers, and long
`proxy_read_timeout`. See `frontend/nginx.conf` and `deploy/nginx.conf`.
