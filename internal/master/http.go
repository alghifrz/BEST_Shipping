package master

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/diuk-solution/best-fleet/internal/auth"
	"github.com/diuk-solution/best-fleet/internal/platform/httpx"
)

func Register(r chi.Router, authSvc *auth.Service, svc *Service) {
	r.With(auth.RequireAuth(authSvc)).Get("/api/vessels", func(w http.ResponseWriter, r *http.Request) {
		actor, ok := auth.PrincipalFromContext(r.Context())
		if !ok {
			httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
			return
		}
		vessels, err := svc.ListForPrincipal(r.Context(), actor)
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "Terjadi kesalahan internal")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": vessels})
	})
}
