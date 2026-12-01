package auth

import (
	"errors"
	"net/http"
	"strings"

	"github.com/diuk-solution/best-fleet/internal/platform/httpx"

	"github.com/go-chi/chi/v5"
)

// RegisterAdmin mounts admin user management under /api/admin/users.
func RegisterAdmin(r chi.Router, svc *Service) {
	h := adminHandlers{svc: svc}
	r.Route("/api/admin/users", func(ur chi.Router) {
		ur.Use(RequireAuth(svc))
		ur.Get("/", h.list)
		ur.Post("/", h.create)
		ur.Put("/{id}", h.update)
		ur.Post("/{id}/reset-password", h.resetPassword)
	})
}

type adminHandlers struct {
	svc *Service
}

func (h adminHandlers) list(w http.ResponseWriter, r *http.Request) {
	actor, ok := PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	items, err := h.svc.ListUsersAdmin(r.Context(), actor)
	if err != nil {
		writeAdminErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h adminHandlers) create(w http.ResponseWriter, r *http.Request) {
	actor, ok := PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	var in CreateUserInput
	if !httpx.DecodeJSON(w, r, &in) {
		return
	}
	item, err := h.svc.CreateUserAdmin(r.Context(), actor, in)
	if err != nil {
		writeAdminErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, item)
}

func (h adminHandlers) update(w http.ResponseWriter, r *http.Request) {
	actor, ok := PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	var in UpdateUserInput
	if !httpx.DecodeJSON(w, r, &in) {
		return
	}
	item, err := h.svc.UpdateUserAdmin(r.Context(), actor, chi.URLParam(r, "id"), in)
	if err != nil {
		writeAdminErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, item)
}

func (h adminHandlers) resetPassword(w http.ResponseWriter, r *http.Request) {
	actor, ok := PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	var in ResetPasswordInput
	if !httpx.DecodeJSON(w, r, &in) {
		return
	}
	if err := h.svc.ResetPasswordAdmin(r.Context(), actor, chi.URLParam(r, "id"), in); err != nil {
		writeAdminErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func writeAdminErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrValidation):
		msg := strings.TrimPrefix(err.Error(), ErrValidation.Error()+": ")
		httpx.WriteError(w, http.StatusBadRequest, "validation_error", msg)
	case errors.Is(err, ErrForbidden):
		httpx.WriteError(w, http.StatusForbidden, "forbidden", "Hanya admin yang dapat mengelola akun")
	case errors.Is(err, ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, "not_found", "Akun tidak ditemukan")
	case errors.Is(err, ErrConflict):
		msg := strings.TrimPrefix(err.Error(), ErrConflict.Error()+": ")
		httpx.WriteError(w, http.StatusConflict, "conflict", msg)
	default:
		httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "Terjadi kesalahan internal")
	}
}
