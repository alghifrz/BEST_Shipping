package auth

import (
	"errors"
	"net/http"
	"time"

	"github.com/diuk-solution/best-fleet/internal/platform/httpx"

	"github.com/go-chi/chi/v5"
)

const cookieName = "session"

// Deps wires auth HTTP handlers.
type Deps struct {
	Service      *Service
	SessionTTL   time.Duration
	CookieSecure bool
}

// Register mounts auth routes under /api/auth.
func Register(r chi.Router, deps Deps) {
	h := handlers{deps: deps}
	r.Route("/api/auth", func(ar chi.Router) {
		ar.Post("/login", h.login)
		ar.Post("/logout", h.logout)
		ar.With(RequireAuth(deps.Service)).Get("/me", h.me)
	})
}

type handlers struct {
	deps Deps
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (h handlers) login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if !httpx.DecodeJSON(w, r, &req) {
		return
	}
	if req.Username == "" || req.Password == "" {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_body", "Nama pengguna dan kata sandi wajib diisi")
		return
	}

	token, principal, err := h.deps.Service.Login(r.Context(), req.Username, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidCredentials):
			httpx.WriteError(w, http.StatusUnauthorized, "invalid_credentials", "Nama pengguna atau kata sandi salah")
		case errors.Is(err, ErrInactiveUser):
			httpx.WriteError(w, http.StatusForbidden, "inactive_user", "Akun tidak aktif")
		default:
			httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "Terjadi kesalahan internal")
		}
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   h.deps.CookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(h.deps.SessionTTL.Seconds()),
	})
	httpx.WriteJSON(w, http.StatusOK, principal)
}

func (h handlers) logout(w http.ResponseWriter, r *http.Request) {
	raw := readSessionCookie(r)
	_ = h.deps.Service.Logout(r.Context(), raw)
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   h.deps.CookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
	w.WriteHeader(http.StatusNoContent)
}

func (h handlers) me(w http.ResponseWriter, r *http.Request) {
	p, ok := PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, p)
}

func readSessionCookie(r *http.Request) string {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return ""
	}
	return c.Value
}
