package auth

import (
	"context"
	"errors"
	"net/http"

	"github.com/diuk-solution/best-fleet/internal/platform/httpx"
)

type ctxKey int

const principalKey ctxKey = 1

// PrincipalFromContext returns the authenticated principal if present.
func PrincipalFromContext(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(principalKey).(Principal)
	return p, ok
}

// RequireAuth rejects requests without a valid session cookie.
func RequireAuth(svc *Service) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			p, err := svc.PrincipalFromToken(r.Context(), readSessionCookie(r))
			if err != nil {
				switch {
				case errors.Is(err, ErrInactiveUser):
					httpx.WriteError(w, http.StatusForbidden, "inactive_user", "Akun tidak aktif")
				default:
					httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
				}
				return
			}
			ctx := context.WithValue(r.Context(), principalKey, p)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
