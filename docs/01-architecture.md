# 01 · Architecture

## Big picture

```
┌──────────────┐  http://localhost:4200   ┌─────────────────────────┐
│   Browser    │ ───────────────────────► │ frontend container      │
│ (Angular SPA)│ ◄─────────────────────── │ nginx :80               │
└──────────────┘   HTML/JS/CSS + JSON     │  /        → static SPA  │
                                          │  /api/*   → proxy ──┐   │
                                          └─────────────────────┼───┘
                                                                │ Docker network (DNS "backend")
                                          ┌─────────────────────▼───┐
                                          │ backend container       │
                                          │ Go net/http :8080       │
                                          └─────────────┬───────────┘
                                                        │ TLS (mongodb+srv://)
                                          ┌─────────────▼───────────┐
                                          │ MongoDB Atlas (cloud)   │
                                          └─────────────────────────┘
```

Three tiers:
1. **Presentation**: Angular 17 SPA, compiled to static files, served by nginx.
2. **Application**: Go HTTP API, stateless, so it can be scaled horizontally.
3. **Data**: MongoDB Atlas, a managed database outside Docker. Backups, replication and upgrades are handled by Atlas.

## Request flow: what happens when the dashboard loads
1. Browser requests `http://localhost:4200/` → nginx returns `index.html` + JS bundles.
2. Angular boots (`main.ts` → `bootstrapApplication`), router lazy-loads `DashboardComponent`.
3. `ngOnInit` → `ApiService.getSummary()` → `HttpClient.get('/api/summary')`.
4. The URL is **relative**, so the browser sends it to the same origin (nginx :4200), which means no CORS.
5. nginx `location /api/` → `proxy_pass http://backend:8080` (Docker's internal DNS resolves `backend`).
6. Go middleware chain: `recoverer → logging → cors → ServeMux` → `Handler.Summary`.
7. `Summary` pings MongoDB (`client.Ping`) to report live DB status and latency.
8. JSON goes back the same path; the component stores it in a **signal**; the template re-renders.

## Why this shape?
- **Same-origin via reverse proxy**: no CORS configuration in production, and a single public port.
- **Stateless API**: no session in memory, so you can run N replicas behind a load balancer.
- **Managed DB**: no database container to back up or patch, and the same DB for every developer.
- **Degraded mode**: the API boots even if Atlas is unreachable and reports the problem instead of crash-looping.

## Folder map
See the root [README](../README.md) and [AGENT.md §4](../AGENT.md).
