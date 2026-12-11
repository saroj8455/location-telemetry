# 12 · Authentication (JWT + bcrypt)

## Flow
```
Register/Login ──► POST /api/auth/{register|login} ──► { token, expiresAt, user }
                                                         │ stored in localStorage
Every REST call ──► Authorization: Bearer <token>  ──► RequireAuth middleware ──► handler (Identity in ctx)
WebSocket       ──► /ws?token=<token>                ──► verified before Upgrade
```

## Passwords: bcrypt
- `bcrypt.GenerateFromPassword(pw, DefaultCost)` produces a salted, deliberately slow hash.
  A stolen DB is expensive to brute-force.
- Compare with `CompareHashAndPassword`, which is constant-time.
- bcrypt only uses the first **72 bytes**, so we cap passwords at 72.
- `PasswordHash` has `json:"-"`, so it is never serialized to clients. A test asserts it.

## JWT (golang-jwt/jwt v5, HS256)
Token = `base64(header).base64(claims).signature`. Claims:
```json
{ "sub": "<userId>", "username": "alice", "iss": "location-telemetry", "iat": 1765450000, "exp": 1765709200 }
```
Verification (`auth.TokenManager.Parse`):
- **Pins the algorithm** (`WithValidMethods(HS256)`). This blocks `alg: none` and RS/HS confusion attacks.
- Checks issuer and requires `exp`.
- The secret comes from `JWT_SECRET` (`.env`). If empty, the server generates a random secret per start,
  which is fine for dev, but every restart logs everyone out.

**Stateless**: the server doesn't store sessions. Any instance can verify a token with the secret.
Trade-off: you can't revoke a single token before `exp` (fix: short TTL + refresh tokens, or a token version stored on the user).

## Middleware
`middleware.RequireAuth(tm)` reads `Authorization: Bearer` (or `?token=`), verifies the token, and puts
`Identity{UserID, Username}` in `r.Context()`. Handlers call `middleware.IdentityFrom(ctx)`.
Unauthenticated requests get `401` + `WWW-Authenticate: Bearer`.

## Security decisions
| Decision | Why |
|---|---|
| Same error for unknown email and wrong password | Don't reveal which emails exist (user enumeration) |
| Unique indexes on email and username | The DB enforces uniqueness even under concurrent registrations (race-safe), and we map the error to 409 |
| Email lower-cased | `Alice@x.com` and `alice@x.com` are the same account |
| Token only added to **our** API URLs (interceptor) | Never leak the JWT to third parties (map tiles!) |
| `?token=` only for `/ws` | Query strings can end up in logs; it is a necessary evil for browser WebSockets. Mitigations: short TTL, nginx log scrubbing, or a one-time WS ticket endpoint |

## Frontend
- `AuthService`: session in a **signal**; `user`, `token`, `isLoggedIn` are `computed`.
  It restores the session from localStorage if not expired.
- `authInterceptor`: adds the header and logs out on 401.
- `authGuard` / `guestGuard`: functional `CanActivateFn`. `returnUrl` is bound to the login
  component as an input via `withComponentInputBinding()`.
- localStorage vs httpOnly cookie: cookies are safer against XSS but need CSRF protection and are awkward
  in Capacitor apps. With localStorage, XSS hygiene matters (Angular escapes templates by default;
  we escape HTML we inject into Leaflet popups).
