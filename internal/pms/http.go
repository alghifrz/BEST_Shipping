package pms

import (
	"encoding/csv"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/diuk-solution/best-fleet/internal/auth"
	"github.com/diuk-solution/best-fleet/internal/platform/httpx"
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
		pr.Get("/engine", h.engineOverview)
		pr.Post("/engine/executions", h.completeEngineTask)
		pr.Put("/engine/categories/{id}", h.saveEngineCategory)
		pr.Get("/deck", h.deckOverview)
		pr.Post("/deck/executions", h.completeDeckTask)
		pr.Put("/deck/categories/{id}", h.saveDeckCategory)
	})
	r.Route("/api/notifications", func(nr chi.Router) {
		nr.Use(auth.RequireAuth(authSvc))
		nr.Get("/", h.listNotifications)
		nr.Get("/unread-count", h.unreadCount)
		nr.Post("/{id}/read", h.markRead)
	})
	r.With(auth.RequireAuth(authSvc)).Get("/api/admin/vessels/{vesselID}/pms-tasks", h.getVesselPMSTasks)
	r.With(auth.RequireAuth(authSvc)).Put("/api/admin/vessels/{vesselID}/pms-tasks", h.saveVesselPMSTasks)
	r.With(auth.RequireAuth(authSvc)).Get("/api/admin/pms/templates", h.adminPMSTemplates)
	r.With(auth.RequireAuth(authSvc)).Post("/api/admin/pms/categories", h.adminCreatePMSCategory)
	r.With(auth.RequireAuth(authSvc)).Patch("/api/admin/pms/categories/{id}", h.adminUpdatePMSCategory)
	r.With(auth.RequireAuth(authSvc)).Post("/api/admin/pms/templates", h.adminCreatePMSTask)
	r.With(auth.RequireAuth(authSvc)).Patch("/api/admin/pms/templates/{id}", h.adminUpdatePMSTask)
	r.With(auth.RequireAuth(authSvc)).Delete("/api/admin/pms/templates/{id}", h.adminDeletePMSTask)
	r.With(auth.RequireAuth(authSvc)).Post("/api/admin/pms/templates/{id}/move", h.adminMovePMSTask)
	r.With(auth.RequireAuth(authSvc)).Get("/api/admin/pms/vessels/{vesselID}/assignment", h.adminVesselPMSAssignment)
	r.With(auth.RequireAuth(authSvc)).Put("/api/admin/pms/vessels/{vesselID}/deck-categories/{equipmentTypeID}", h.adminSetVesselDeckCategory)
	r.With(auth.RequireAuth(authSvc)).Put("/api/admin/pms/vessels/{vesselID}/engine-categories/{equipmentTypeID}", h.adminSetVesselEngineCategory)
	r.With(auth.RequireAuth(authSvc)).Put("/api/admin/pms/vessel-equipment/{id}/active", h.adminSetVesselEngineSlot)
	r.With(auth.RequireAuth(authSvc)).Post("/api/admin/pms/vessels/{vesselID}/seed-engine", h.adminSeedVesselEngine)
	r.With(auth.RequireAuth(authSvc)).Get("/api/admin/pms/vessels/{vesselID}/tracking", h.adminVesselPMSTracking)
	r.With(auth.RequireAuth(authSvc)).Get("/api/admin/pms/fleet-summary", h.adminFleetMonthlySummary)
}

func (h handlers) adminVesselPMSTracking(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	q := r.URL.Query()
	out, err := h.svc.VesselPMSTrackingAdmin(
		r.Context(),
		actor,
		chi.URLParam(r, "vesselID"),
		q.Get("from"),
		q.Get("to"),
		q.Get("department"),
	)
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h handlers) adminFleetMonthlySummary(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	q := r.URL.Query()
	year, err := strconv.Atoi(strings.TrimSpace(q.Get("year")))
	if err != nil || year == 0 {
		httpx.WriteError(w, http.StatusBadRequest, "validation", "Tahun wajib diisi")
		return
	}
	month, err := strconv.Atoi(strings.TrimSpace(q.Get("month")))
	if err != nil || month == 0 {
		httpx.WriteError(w, http.StatusBadRequest, "validation", "Bulan wajib diisi")
		return
	}
	out, err := h.svc.FleetMonthlySummaryAdmin(r.Context(), actor, year, month)
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h handlers) saveEngineCategory(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	var input SaveCategoryInput
	if !httpx.DecodeJSON(w, r, &input) {
		return
	}
	if err := h.svc.SaveCategoryChecklist(r.Context(), actor, chi.URLParam(r, "id"), DeptEngine, input); err != nil {
		writeErr(w, err)
		return
	}
	out, err := h.svc.EngineOverview(r.Context(), actor, "")
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h handlers) saveDeckCategory(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	var input SaveCategoryInput
	if !httpx.DecodeJSON(w, r, &input) {
		return
	}
	if err := h.svc.SaveCategoryChecklist(r.Context(), actor, chi.URLParam(r, "id"), DeptDeck, input); err != nil {
		writeErr(w, err)
		return
	}
	out, err := h.svc.DeckOverview(r.Context(), actor, "")
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h handlers) deckOverview(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	out, err := h.svc.DeckOverview(r.Context(), actor, r.URL.Query().Get("vessel_id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h handlers) completeDeckTask(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	var input CompleteDeckTaskInput
	if !httpx.DecodeJSON(w, r, &input) {
		return
	}
	out, err := h.svc.CompleteDeckTask(r.Context(), actor, input)
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, out)
}

func (h handlers) adminCreatePMSCategory(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	var body CreatePMSCategoryInput
	if !httpx.DecodeJSON(w, r, &body) {
		return
	}
	out, err := h.svc.CreatePMSCategory(r.Context(), actor, body)
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h handlers) adminUpdatePMSCategory(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	var body UpdatePMSCategoryInput
	if !httpx.DecodeJSON(w, r, &body) {
		return
	}
	out, err := h.svc.UpdatePMSCategory(r.Context(), actor, chi.URLParam(r, "id"), body)
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h handlers) adminCreatePMSTask(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	var body SavePMSTaskTemplateInput
	if !httpx.DecodeJSON(w, r, &body) {
		return
	}
	out, err := h.svc.CreatePMSTaskTemplate(r.Context(), actor, body)
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h handlers) adminUpdatePMSTask(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	var body UpdatePMSTaskTemplateInput
	if !httpx.DecodeJSON(w, r, &body) {
		return
	}
	out, err := h.svc.UpdatePMSTaskTemplate(r.Context(), actor, chi.URLParam(r, "id"), body)
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h handlers) adminDeletePMSTask(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	out, err := h.svc.DeletePMSTaskTemplate(r.Context(), actor, chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h handlers) adminMovePMSTask(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	var body struct {
		Direction int `json:"direction"`
	}
	if !httpx.DecodeJSON(w, r, &body) {
		return
	}
	out, err := h.svc.MovePMSTaskTemplate(r.Context(), actor, chi.URLParam(r, "id"), body.Direction)
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h handlers) adminVesselPMSAssignment(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	dept := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("department")))
	if dept == "" {
		dept = DeptDeck
	}
	out, err := h.svc.VesselPMSAssignmentAdmin(r.Context(), actor, chi.URLParam(r, "vesselID"), dept)
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h handlers) adminSetVesselDeckCategory(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	var body struct {
		Enabled bool `json:"enabled"`
	}
	if !httpx.DecodeJSON(w, r, &body) {
		return
	}
	out, err := h.svc.SetVesselDeckCategory(r.Context(), actor, chi.URLParam(r, "vesselID"), chi.URLParam(r, "equipmentTypeID"), body.Enabled)
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h handlers) adminSetVesselEngineCategory(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	var body struct {
		Enabled bool `json:"enabled"`
	}
	if !httpx.DecodeJSON(w, r, &body) {
		return
	}
	out, err := h.svc.SetVesselEngineCategory(r.Context(), actor, chi.URLParam(r, "vesselID"), chi.URLParam(r, "equipmentTypeID"), body.Enabled)
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h handlers) adminSetVesselEngineSlot(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	var body struct {
		Enabled bool `json:"enabled"`
	}
	if !httpx.DecodeJSON(w, r, &body) {
		return
	}
	out, err := h.svc.SetVesselEngineSlot(r.Context(), actor, chi.URLParam(r, "id"), body.Enabled)
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h handlers) adminSeedVesselEngine(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	var body struct {
		Ae3Active bool `json:"ae3_active"`
	}
	_ = httpx.DecodeJSON(w, r, &body)
	out, err := h.svc.SeedVesselEngineAdmin(r.Context(), actor, chi.URLParam(r, "vesselID"), body.Ae3Active)
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h handlers) adminPMSTemplates(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	dept := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("department")))
	if dept == "" {
		dept = DeptEngine
	}
	out, err := h.svc.TemplateCatalogAdmin(r.Context(), actor, dept)
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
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

func (h handlers) engineOverview(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	out, err := h.svc.EngineOverview(r.Context(), actor, r.URL.Query().Get("vessel_id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h handlers) completeEngineTask(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	var in CompleteEngineTaskInput
	if !httpx.DecodeJSON(w, r, &in) {
		return
	}
	out, err := h.svc.CompleteEngineTask(r.Context(), actor, in)
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, out)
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
