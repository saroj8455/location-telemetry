# 04 · Frontend (Angular 17)

## Layout
```
frontend/src/
├── main.ts                         # bootstrapApplication(AppComponent, appConfig)
├── environments/                   # environment.ts (web), .development.ts, .mobile.ts (Capacitor)
└── app/
    ├── app.component.ts            # shell: toolbar, nav, socket status dot, user menu
    ├── app.config.ts               # router, HttpClient + interceptors, animations
    ├── app.routes.ts               # lazy routes + guards
    ├── core/
    │   ├── config/api.config.ts    # API_BASE, wsUrl()
    │   ├── models/                 # api-summary, auth, realtime (WsEvent union)
    │   ├── services/               # api, auth, socket, location
    │   ├── interceptors/           # auth (Bearer + 401 logout), http-error
    │   └── guards/                 # authGuard, guestGuard
    └── features/
        ├── dashboard/              # API summary (public)
        ├── auth/                   # login, register
        ├── chat/                   # rooms + history + live messages
        └── tracker/                # Leaflet live map + share toggle
frontend/capacitor.config.ts, frontend/android/, frontend/scripts/android-run.ps1
```
**core** holds singletons (services, interceptors, guards, models). **features** holds pages, all lazy-loaded.

## Services (the heart of the app)
| Service | Responsibility |
|---|---|
| `AuthService` | Session signal (`user`, `token`, `isLoggedIn`), login/register/logout, persist in localStorage |
| `SocketService` | One WebSocket per login (an `effect` on the token), typed `on(type)`, backoff reconnect, re-join rooms |
| `LocationService` | GPS source (background plugin on native, Geolocation on web) → WS or HTTP ping; throttling; device id |
| `ApiService` | All REST URLs |

`NgZone`: Capacitor plugin callbacks and Leaflet events happen outside Angular. We `zone.run()`
callbacks that update UI state, and `runOutsideAngular()` for Leaflet so map panning doesn't trigger change detection.

## Angular 17 features used (and why)
| Feature | Where | Why |
|---|---|---|
| **Standalone components** | everywhere | No NgModules; each component declares its own `imports`. Less boilerplate, better tree-shaking. |
| `bootstrapApplication` + `ApplicationConfig` | `main.ts`, `app.config.ts` | Replaces `AppModule`. |
| `provideHttpClient(withFetch(), withInterceptors())` | `app.config.ts` | Functional providers; fetch backend; functional interceptors. |
| `provideAnimationsAsync()` | `app.config.ts` | Material needs animations; async loads them lazily. |
| **Lazy `loadComponent`** | `app.routes.ts` | Each page is a separate JS chunk, so the initial load is smaller. |
| **Signals** (`signal`, `.set`, `()`) | `DashboardComponent` | Fine-grained reactivity; prepares for zoneless change detection. |
| **Built-in control flow** `@if / @else / @for` | dashboard template | Replaces `*ngIf/*ngFor`; faster, type-narrowing, no import needed. |
| `inject()` | services and components | Function-based DI; works in fields and functions. |
| `effect()` + `computed()` | SocketService, AuthService | React to login/logout without manual subscriptions |
| Functional guards / interceptors | `auth.guards.ts`, `auth.interceptor.ts` | Plain functions using `inject()`, no classes |
| `input()` + `withComponentInputBinding()` | LoginComponent `returnUrl` | Query params bound straight to component inputs |
| `viewChild()` signal queries | chat, tracker | Signal-based view queries |
| `takeUntilDestroyed` | chat, tracker | Auto-unsubscribe tied to `DestroyRef` |
| `esbuild` "application" builder | `angular.json` | New default builder in 17, with much faster builds. |

## Material + Bootstrap: how they coexist
- **Angular Material** provides **components** (toolbar, card, button, chips, table, spinner) and the theme (`indigo-pink` prebuilt).
- **Bootstrap** provides **only** `bootstrap-grid.min.css` and `bootstrap-utilities.min.css`:
  - Grid: `container`, `row`, `col-12 col-md-6 col-lg-3`, `g-4`
  - Utilities: `d-flex`, `align-items-center`, `justify-content-between`, `gap-3`, `mb-4`, `py-5`, `text-muted`, `fs-5`, `w-100`
- We deliberately **don't** load `bootstrap.min.css`. Its reboot and component styles (`.btn`, `.card`, typography)
  would override Material's look. This is a common interview question.

## Data flow in the dashboard
```
ngOnInit → load()
  loading.set(true)
  api.getSummary()  ──HTTP──► /api/summary
     .pipe(finalize(() => loading.set(false)))
     .subscribe({ next: summary.set(data), error: error.set(msg) })
template: @if (summary(); as s) { ...cards... }
```

## API URL strategy
| Build | apiBaseUrl | WebSocket |
|---|---|---|
| web (Docker / `ng build`) | `/api` (relative, nginx proxies) | derived: `ws(s)://<host>/ws` |
| `ng serve` | `/api` (proxy.conf.json → :8080, `ws: true`) | derived |
| `mobile` (Capacitor) | `http://127.0.0.1:4200/api` (adb reverse) | `ws://127.0.0.1:4200/ws` |

See [13-capacitor-android.md](13-capacitor-android.md) for why the mobile build uses 127.0.0.1.

## Commands
```bash
npm start          # dev server + proxy (Node 18/20)
npm run build      # production build → dist/frontend/browser
npm run build:mobile   # Capacitor build (environment.mobile.ts)
npm run android:run    # build + install + launch on a USB phone
```

## Adding a page
1. `features/<name>/<name>.component.ts` (standalone).
2. Route in `app.routes.ts` with `loadComponent`.
3. HTTP calls go in a service under `core/services`, never in the component.
