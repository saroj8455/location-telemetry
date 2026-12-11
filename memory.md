# memory.md: project state and hand-off log

> Living file. Update it at the end of every work session so the next person/agent
> can continue immediately. Newest entries at the top of the Task log.

## Current status (2026-12-11)
- Branch **`feature/realtime-tracking-chat`** (from `main`). All 9 build phases are done, committed and verified
  (see `docs/10-realtime-feature-plan.md`). **Waiting on: real-device test on the user's Pixel 6a over USB.**
- Backend (Go 1.27): JWT auth, channel-based WebSocket hub (rooms + location watchers), chat + location REST,
  HTTP location ping (background fallback) → broadcast, 2dsphere nearby, TTL history, device_status latest.
  `go test -race` green (auth, middleware, hub, handlers incl. WS e2e).
- Frontend (Angular 17): login/register, chat, Leaflet live map, Socket/Location/Auth services.
  Capacitor 7 Android project builds `app-debug.apk` (`frontend/android`).
- Docker stack rebuilt and running; verified live against Atlas through nginx (chat, WS location, HTTP ping
  broadcast, history, origin check 403/101, bad-token reject).
- Root `.env` has `MONGODB_URI`, `JWT_SECRET` (appended 2026-12-11), `JWT_TTL_HOURS`, `LOCATION_TTL_DAYS`.
- Smoke/e2e test users exist in Atlas (`smoke*`, `e2e*`, `orig*`, emails `@test.dev` / `@e2e.dev`); safe to delete.

## Next steps
1. **Phone test** (user connects Pixel 6a): `adb devices` → `cd frontend && npm run android:run`.
   Scenarios in docs/13: foreground tracking (via ws), background/locked (via http), chat with PC user, reconnect.
2. Fix whatever the device test reveals (permissions UX, notification, WebView quirks); then push the branch + open PR.
3. Backlog (docs/10): rate limiting, Redis pub/sub for multi-instance, refresh tokens, private rooms/visibility,
   offline fix queue, frontend tests + CI, iOS.

## Demo data
- Seed script: `node scripts/seed-users.mjs [baseUrl]` (idempotent, via the API).
- Users: alice / bob / charlie / diana `@demo.dev`, password **`Demo@1234`** for all.

## Known gotchas
- **Git rule: don't commit/push directly; user reviews first, commits only on explicit OK.**
- Atlas: add your IP to **Network Access**, else ping times out. URL-encode special chars in the password.
- Local Node v26: Angular 17 prints "Unsupported" but builds fine. Docker uses Node 20.
- `JAVA_HOME` points to JDK 17. Android Gradle (Capacitor 7) needs JDK 21 → use `npm run android:run` or set JAVA_HOME per command.
- Mobile build calls `http://127.0.0.1:4200` (NOT localhost: Capacitor intercepts localhost) and needs `adb reverse tcp:4200 tcp:4200`
  (lost on unplug; `npm run android:reinstall` re-applies).
- `android:usesCleartextTraffic="true"` + `androidScheme: 'http'` are DEV settings; production = https/wss.
- background-geolocation needs `android.useLegacyBridge: true`; Android 13+ needs notification permission (requested via local-notifications).
- Only Bootstrap grid/utilities CSS is loaded; `btn`, `card` etc. from Bootstrap do NOT exist (use Material).
- Leaflet divIcon styles must be global (`styles.scss`), not component-scoped.
- TTL change on an existing index → conflict warning in logs; drop `ttl_timestamp` index in Atlas to apply.
- Changing `JWT_SECRET` logs everyone out (401 → interceptor logs out).

## Task log
- **2026-12-11**: Premium phone bottom nav (UNCOMMITTED, awaiting review): floating glass bar, sliding gradient pill
  (`activeIndex` signal → CSS `--i`), outlined/filled icons, live dot on Map while sharing; chat height adjusted.
  Verified: Playwright audit 16/16 ok; app uninstalled + fresh install on Pixel 6a.
- **2026-12-11**: Branding + mobile fixes (UNCOMMITTED, awaiting review): new landing page `features/home`, API summary
  moved to `/status`, logo/favicon, top bar + phone bottom nav, root-cause fix for 24px mobile overflow (missing
  `box-sizing: border-box` because Bootstrap reboot isn't loaded), chat rooms row scrolls horizontally, map-first layout
  on phones (CSS grid areas), toolbar colours via `--mat-toolbar-container-text-color`, Android launcher icons +
  splash + brand colours. Verified: Playwright audit 8 pages × (412px, 1366px) = no overflow, no console errors;
  APK rebuilt and reinstalled on Pixel 6a.
- **2026-12-11**: Seeded 4 demo users (`scripts/seed-users.mjs`); installed debug APK on Pixel 6a (USB). New rule: no direct commits. (Uncommitted, awaiting review.)
- **2026-12-11**: Implemented the full real-time feature on `feature/realtime-tracking-chat`:
  backend (auth, hub, chat/location APIs, indexes, Go 1.27, Makefile, deploy/), frontend (services, pages, Leaflet),
  Capacitor Android + `scripts/android-run.ps1`, nginx `/ws`, docs 10–14 + updates to 01–09, AGENT/CLAUDE/memory.
  Commits: backend `b2e2e74`, frontend `0ba70de`, docs (this commit). Verified: race tests, live Atlas e2e via nginx, APK build.
- **2026-12-11**: Root `.env` configured with Atlas URI; verified `/api/summary` reports `connected: true` (~100 ms ping).
- **2026-12-11**: Initial scaffold created (backend, frontend, Docker, docs, AGENT.md/CLAUDE.md/memory.md).
  Verified: `go vet` + `go test` pass, `docker compose build` succeeds. Pushed to github.com/saroj8455/location-telemetry (main).
