package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/location-telemetry/backend/internal/auth"
)

type ctxKey int

const userKey ctxKey = iota

// Identity is the authenticated caller, taken from the verified JWT.
type Identity struct {
	UserID   string
	Username string
}

// WithIdentity stores the identity in a context (exported for tests).
func WithIdentity(ctx context.Context, id Identity) context.Context {
	return context.WithValue(ctx, userKey, id)
}

// IdentityFrom returns the identity set by RequireAuth.
func IdentityFrom(ctx context.Context) (Identity, bool) {
	id, ok := ctx.Value(userKey).(Identity)
	return id, ok
}

// TokenFromRequest reads the JWT from "Authorization: Bearer <t>" or, for
// WebSockets (browsers cannot set headers on `new WebSocket()`), from ?token=.
func TokenFromRequest(r *http.Request) string {
	if h := r.Header.Get("Authorization"); strings.HasPrefix(h, "Bearer ") {
		return strings.TrimPrefix(h, "Bearer ")
	}
	return r.URL.Query().Get("token")
}

// RequireAuth rejects requests without a valid JWT and puts the Identity in the context.
func RequireAuth(tm *auth.TokenManager) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, err := tm.Parse(TokenFromRequest(r))
			if err != nil {
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("WWW-Authenticate", `Bearer realm="api"`)
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"error":"unauthorized"}`))
				return
			}
			ctx := WithIdentity(r.Context(), Identity{UserID: claims.Subject, Username: claims.Username})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
