package pms

import (
	"encoding/csv"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/diuk-solution/best-fleet/internal/auth"
	"github.com/diuk-solution/best-fleet/internal/platform/httpx"
	"github.com/go-chi/chi/v5"
)

type Deps struct {
	Service *Service
}

func Register(r chi.Router, authSvc *auth.Service, deps Deps) {
	h := handlers{svc: deps.Service}
	r.Route("/api/pms", func(pr chi.Router) {
		pr.Use(auth.RequireAuth(authSvc))
		pr.Get("/checklists", h.list)
		pr.Get("/checklists/mine", h.listMine)
		pr.Get("/checklists/{id}", h.get)
		pr.Post("/checklists/{id}/submit", h.submit)
		pr.Get("/recap", h.recap)
		pr.Get("/recap/export", h.recapExport)
		pr.Post("/generate", h.generate) // admin: trigger for current/ given period (demo)
	})
	r.Route("/api/notifications", func(nr chi.Router) {
		nr.Use(auth.RequireAuth(authSvc))
		nr.Get("/", h.listNotifications)
		nr.Get("/unread-count", h.unreadCount)
		nr.Post("/{id}/read", h.markRead)
	})
	r.With(auth.RequireAuth(authSvc)).Get("/api/admin/vessels/{vesselID}/pms-tasks", h.getVesselPMSTasks)
	r.With(auth.RequireAuth(authSvc)).Put("/api/admin/vessels/{vesselID}/pms-tasks", h.saveVesselPMSTasks)
}

func (h handlers) getVesselPMSTasks(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	items, err := h.svc.GetVesselPMSTasksAdmin(r.Context(), actor, chi.URLParam(r, "vesselID"))
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h handlers) saveVesselPMSTasks(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	var body SaveVesselPMSTasksInput
	if !httpx.DecodeJSON(w, r, &body) {
		return
	}
	items, err := h.svc.SaveVesselPMSTasksAdmin(r.Context(), actor, chi.URLParam(r, "vesselID"), body)
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

type handlers struct {
	svc *Service
}

func (h handlers) list(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	rows, err := h.svc.ListAdmin(r.Context(), actor, r.URL.Query().Get("period"))
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"period": normalizePeriodOrCurrent(r.URL.Query().Get("period")),
		"items":  rows,
	})
}

func (h handlers) listMine(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	limit := int32(12)
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			limit = int32(n)
		}
	}
	rows, err := h.svc.ListMine(r.Context(), actor, limit)
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": rows})
}

func (h handlers) get(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	detail, err := h.svc.GetChecklist(r.Context(), actor, chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, detail)
}

func (h handlers) submit(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	var in SubmitInput
	if !httpx.DecodeJSON(w, r, &in) {
		return
	}
	detail, err := h.svc.Submit(r.Context(), actor, chi.URLParam(r, "id"), in)
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, detail)
}

func (h handlers) recap(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	out, err := h.svc.YearRecap(r.Context(), actor, r.URL.Query().Get("year"))
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h handlers) recapExport(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	out, err := h.svc.YearRecap(r.Context(), actor, r.URL.Query().Get("year"))
	if err != nil {
		writeErr(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=pms-recap-%d.csv", out.Year))
	cw := csv.NewWriter(w)
	header := []string{"vessel", "department"}
	for _, m := range []string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"} {
		header = append(header, m+"_actual", m+"_plan", m+"_percent")
	}
	_ = cw.Write(header)
	for _, row := range out.Rows {
		line := []string{row.VesselName, row.Department}
		for _, cell := range row.Months {
			if cell == nil {
				line = append(line, "", "", "")
				continue
			}
			line = append(line,
				strconv.Itoa(int(cell.Actual)),
				strconv.Itoa(int(cell.Plan)),
				strconv.Itoa(cell.Percent),
			)
		}
		_ = cw.Write(line)
	}
	cw.Flush()
}

func (h handlers) generate(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	if actor.Role != auth.RoleAdmin {
		httpx.WriteError(w, http.StatusForbidden, "forbidden", "Hanya admin yang dapat membuat checklist PMS")
		return
	}
	res, err := h.svc.GenerateMonthly(r.Context(), r.URL.Query().Get("period"))
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, res)
}

func (h handlers) listNotifications(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	rows, err := h.svc.ListNotifications(r.Context(), actor, 30)
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": rows})
}

func (h handlers) unreadCount(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	n, err := h.svc.UnreadCount(r.Context(), actor)
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"count": n})
}

func (h handlers) markRead(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	n, err := h.svc.MarkRead(r.Context(), actor, chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, n)
}

func writeErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrValidation):
		msg := strings.TrimPrefix(err.Error(), ErrValidation.Error()+": ")
		httpx.WriteError(w, http.StatusBadRequest, "validation_error", msg)
	case errors.Is(err, ErrForbidden):
		httpx.WriteError(w, http.StatusForbidden, "forbidden", "Anda tidak berhak mengakses data ini")
	case errors.Is(err, ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, "not_found", "Data tidak ditemukan")
	default:
		httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "Terjadi kesalahan internal")
	}
}

func normalizePeriodOrCurrent(period string) string {
	p, err := normalizePeriod(period)
	if err != nil {
		return CurrentPeriod()
	}
	return p
}
