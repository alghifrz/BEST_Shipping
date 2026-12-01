package master

import (
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/diuk-solution/best-fleet/internal/auth"
	"github.com/diuk-solution/best-fleet/internal/platform/httpx"
)

func RegisterAdmin(r chi.Router, authSvc *auth.Service, svc *Service) {
	h := adminHandlers{svc: svc}
	r.Route("/api/admin/vessels", func(vr chi.Router) {
		vr.Use(auth.RequireAuth(authSvc))
		vr.Get("/", h.list)
		vr.Post("/", h.create)
		vr.Put("/{id}", h.update)
	})
}

type adminHandlers struct {
	svc *Service
}

func (h adminHandlers) list(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	items, err := h.svc.ListVesselsAdmin(r.Context(), actor)
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h adminHandlers) create(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	var in UpsertVesselInput
	if !httpx.DecodeJSON(w, r, &in) {
		return
	}
	item, err := h.svc.CreateVesselAdmin(r.Context(), actor, in)
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, item)
}

func (h adminHandlers) update(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	var in UpsertVesselInput
	if !httpx.DecodeJSON(w, r, &in) {
		return
	}
	item, err := h.svc.UpdateVesselAdmin(r.Context(), actor, chi.URLParam(r, "id"), in)
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, item)
}

func writeErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrValidation):
		msg := strings.TrimPrefix(err.Error(), ErrValidation.Error()+": ")
		httpx.WriteError(w, http.StatusBadRequest, "validation_error", msg)
	case errors.Is(err, ErrForbidden):
		httpx.WriteError(w, http.StatusForbidden, "forbidden", "Hanya admin yang dapat mengelola kapal")
	case errors.Is(err, ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, "not_found", "Kapal tidak ditemukan")
	case errors.Is(err, ErrConflict):
		msg := strings.TrimPrefix(err.Error(), ErrConflict.Error()+": ")
		httpx.WriteError(w, http.StatusConflict, "conflict", msg)
	default:
		httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "Terjadi kesalahan internal")
	}
}
