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
        ├── home/                   # branded landing page (/), CTAs depend on login state
        ├── status/                 # system status (/status): API summary, DB, WS clients, endpoints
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

## Branding and responsive shell
- Brand: logo `src/assets/brand/logo.svg` (also the favicon), primary `#283593`, accent `#4dd0e1`, `theme-color` meta.
- Shell (`app.component.*`): top bar with logo on all sizes; nav links in the top bar from `md` up;
  on phones a **bottom navigation bar** (Home, Map, Chat, Status) like a native app. It is a floating
  "glass" bar (`backdrop-filter: blur`, inset from the edges, safe-area aware). One gradient pill slides to the
  active tab: `AppComponent.activeIndex` (a `computed` over the router URL via `toSignal(NavigationEnd)`) is
  written to the CSS variable `--i`, and the pill moves with `transform: translateX(calc(var(--i) * 100%))`.
  Transforms are GPU-composited, so the animation stays smooth even in the Android WebView. Inactive icons use
  the *Material Icons Outlined* font and active ones the filled font (`mat-icon [fontSet]`). A pulsing green dot
  on *Map* shows that location sharing is on. `prefers-reduced-motion` turns the animations off.
  `viewport-fit=cover` + `env(safe-area-inset-*)` keep content clear of notches and gesture bars.
- Toolbar colours use Material **tokens**: `--mat-toolbar-container-text-color` (buttons inside a toolbar read
  their label colour from it). Setting `color:` on the button loses to Material's selectors.
- Android launcher icon and splash: sources in `frontend/assets/` (icon-only, icon-foreground, icon-background,
  splash); rendered into `android/app/src/main/res/mipmap-*` / `drawable-*`. To regenerate with the standard tool:
  `npx @capacitor/assets generate --android --iconBackgroundColor "#283593" --splashBackgroundColor "#283593"`.

### Lesson: the 24 px mobile overflow
Bootstrap's grid gives `.container` `width: 100%` plus 12 px side padding and **assumes `box-sizing: border-box`**,
which is set by Bootstrap's *reboot* CSS. We load only grid + utilities (no reboot), so every page was 24 px wider than
the phone. Fix: one global `*, *::before, *::after { box-sizing: border-box; }` in `styles.scss`. Also note that
`.table-responsive` belongs to Bootstrap's *tables* CSS, not utilities, so we use our own `.scroll-x` helper.
Overflow is checked automatically (Playwright: compare `scrollWidth` to the viewport at 412 px and 1366 px on every page).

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
