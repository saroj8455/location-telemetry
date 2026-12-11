# 04 · Frontend (Angular 17)

## Layout
```
frontend/src/
├── main.ts                       # bootstrapApplication(AppComponent, appConfig)
├── index.html                    # Roboto + Material Icons fonts
├── styles.scss                   # global styles
├── environments/                 # apiBaseUrl per build configuration
└── app/
    ├── app.component.ts          # shell: Material toolbar + <router-outlet>
    ├── app.config.ts             # global providers
    ├── app.routes.ts             # lazy routes
    ├── core/                     # singletons used app-wide
    │   ├── models/               # TS interfaces = API contract
    │   ├── services/api.service  # all HTTP calls
    │   └── interceptors/         # functional HTTP interceptors
    └── features/dashboard/       # one folder per feature/page
```
**core** holds things created once (services, interceptors, models). **features** holds pages. Later, **shared** will hold reusable dumb components.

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
`environment.apiBaseUrl = '/api'` (relative) in **both** environments:
- Docker: nginx proxies `/api` to the backend container.
- `ng serve`: `proxy.conf.json` forwards `/api` to `localhost:8080`.

So the same build works anywhere with no hard-coded hosts and no CORS.

## Commands
```bash
npm start          # dev server + proxy (Node 18/20)
npm run build      # production build → dist/frontend/browser
```

## Adding a page
1. `features/<name>/<name>.component.ts` (standalone).
2. Route in `app.routes.ts` with `loadComponent`.
3. HTTP calls go in a service under `core/services`, never in the component.
