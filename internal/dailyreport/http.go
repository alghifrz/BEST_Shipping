package dailyreport

import (
	"encoding/csv"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/diuk-solution/best-fleet/internal/auth"
	"github.com/diuk-solution/best-fleet/internal/platform/httpx"
)

type Deps struct {
	Service *Service
}

func Register(r chi.Router, authSvc *auth.Service, deps Deps) {
	h := handlers{svc: deps.Service}
	r.Route("/api/daily-reports", func(dr chi.Router) {
		dr.Use(auth.RequireAuth(authSvc))
		dr.Post("/", h.submit)
		dr.Get("/", h.list)
		dr.Get("/export", h.exportCSV)
		dr.Get("/mine", h.listMine)
		dr.Get("/missing-today", h.missingToday)
		dr.Get("/previous-rh", h.previousRH)
		dr.Get("/{id}", h.get)
		dr.Get("/{id}/photos", h.listPhotos)
		dr.Post("/{id}/photos", h.uploadPhoto)
		dr.Get("/{id}/photos/{photoID}", h.getPhoto)
	})
	r.With(auth.RequireAuth(authSvc)).Get("/api/meta/checklist-items", h.checklistMeta)
	r.Route("/api/admin/vessels/{vesselID}", func(ar chi.Router) {
		ar.Use(auth.RequireAuth(authSvc))
		ar.Get("/daily-checklist", h.getVesselChecklist)
		ar.Put("/daily-checklist", h.saveVesselChecklist)
		ar.Get("/daily-running-hours", h.getVesselRHFields)
		ar.Put("/daily-running-hours", h.saveVesselRHFields)
	})
}

type handlers struct {
	svc *Service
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
	detail, err := h.svc.Submit(r.Context(), actor, in)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, detail)
}

func (h handlers) get(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	detail, err := h.svc.Get(r.Context(), actor, chi.URLParam(r, "id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, detail)
}

func (h handlers) listMine(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	limit := int32(30)
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			limit = int32(n)
		}
	}
	rows, err := h.svc.ListMine(r.Context(), actor, limit)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": rows})
}

func (h handlers) list(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	q := r.URL.Query()
	limit := int32(50)
	if v := q.Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			limit = int32(n)
		}
	}
	rows, err := h.svc.ListAdmin(r.Context(), actor, q.Get("from"), q.Get("to"), q.Get("vessel_id"), q.Get("operational_status"), limit)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": rows})
}

func (h handlers) missingToday(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	rows, err := h.svc.MissingToday(r.Context(), actor)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": rows})
}

func (h handlers) previousRH(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	vesselID := strings.TrimSpace(r.URL.Query().Get("vessel_id"))
	date := strings.TrimSpace(r.URL.Query().Get("date"))
	if vesselID == "" || date == "" {
		httpx.WriteError(w, http.StatusBadRequest, "validation_error", "vessel_id dan date wajib")
		return
	}
	prev, err := h.svc.GetPreviousRH(r.Context(), actor, vesselID, date)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"previous": prev})
}

func (h handlers) listPhotos(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	items, err := h.svc.ListPhotos(r.Context(), actor, chi.URLParam(r, "id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h handlers) uploadPhoto(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	if err := r.ParseMultipartForm(9 << 20); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "validation_error", "Unggahan tidak valid")
		return
	}
	file, hdr, err := r.FormFile("photo")
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "validation_error", "File photo wajib")
		return
	}
	defer file.Close()
	ct := hdr.Header.Get("Content-Type")
	item, err := h.svc.AddPhoto(r.Context(), actor, chi.URLParam(r, "id"), hdr.Filename, ct, file, hdr.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, item)
}

func (h handlers) getPhoto(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	abs, ct, name, err := h.svc.OpenPhoto(r.Context(), actor, chi.URLParam(r, "id"), chi.URLParam(r, "photoID"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	f, err := os.Open(abs)
	if err != nil {
		httpx.WriteError(w, http.StatusNotFound, "not_found", "File tidak ditemukan")
		return
	}
	defer f.Close()
	mod := time.Now()
	if st, err := f.Stat(); err == nil {
		mod = st.ModTime()
	}
	if ct != "" {
		w.Header().Set("Content-Type", ct)
	}
	if name != "" {
		w.Header().Set("Content-Disposition", fmt.Sprintf("inline; filename=%q", name))
	}
	http.ServeContent(w, r, name, mod, f)
}

func (h handlers) exportCSV(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	q := r.URL.Query()
	rows, err := h.svc.ListAdmin(r.Context(), actor, q.Get("from"), q.Get("to"), q.Get("vessel_id"), q.Get("operational_status"), 5000)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=daily-reports.csv")
	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"id", "vessel", "report_date", "inspector", "operational_status", "submitted_at"})
	for _, row := range rows {
		_ = cw.Write([]string{
			row.ID, row.VesselName, row.ReportDate, row.InspectorName, row.OperationalStatus,
			row.SubmittedAt.Format("2006-01-02 15:04:05"),
		})
	}
	cw.Flush()
}

func (h handlers) checklistMeta(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	vesselID := strings.TrimSpace(r.URL.Query().Get("vessel_id"))
	if vesselID == "" {
		httpx.WriteError(w, http.StatusBadRequest, "validation_error", "vessel_id wajib")
		return
	}
	if actor.Role == auth.RoleKKM && !containsVessel(actor.VesselIDs, vesselID) {
		httpx.WriteError(w, http.StatusForbidden, "forbidden", "Anda tidak berhak mengakses data ini")
		return
	}
	items, err := h.svc.ListActiveChecklistForVessel(r.Context(), vesselID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	rhFields, err := h.svc.ListActiveRHFieldsForVessel(r.Context(), vesselID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": items, "rh_fields": rhFields})
}

func (h handlers) getVesselChecklist(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	items, err := h.svc.GetVesselChecklistAdmin(r.Context(), actor, chi.URLParam(r, "vesselID"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h handlers) saveVesselChecklist(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	var body SaveVesselChecklistInput
	if !httpx.DecodeJSON(w, r, &body) {
		return
	}
	items, err := h.svc.SaveVesselChecklistAdmin(r.Context(), actor, chi.URLParam(r, "vesselID"), body)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h handlers) getVesselRHFields(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	items, err := h.svc.GetVesselRHFieldsAdmin(r.Context(), actor, chi.URLParam(r, "vesselID"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h handlers) saveVesselRHFields(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu")
		return
	}
	var body SaveVesselRHFieldsInput
	if !httpx.DecodeJSON(w, r, &body) {
		return
	}
	items, err := h.svc.SaveVesselRHFieldsAdmin(r.Context(), actor, chi.URLParam(r, "vesselID"), body)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

func containsVessel(ids []string, id string) bool {
	for _, x := range ids {
		if x == id {
			return true
		}
	}
	return false
}

func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrRHWarnings):
		var rw *RHWarningsError
		details := []string{}
		if errors.As(err, &rw) {
			details = rw.Warnings
		}
		httpx.WriteErrorDetails(w, http.StatusConflict, "rh_warnings", "Running hours perlu konfirmasi", details)
	case errors.Is(err, ErrValidation):
		msg := err.Error()
		msg = strings.TrimPrefix(msg, ErrValidation.Error()+": ")
		httpx.WriteError(w, http.StatusBadRequest, "validation_error", msg)
	case errors.Is(err, ErrForbidden):
		httpx.WriteError(w, http.StatusForbidden, "forbidden", "Anda tidak berhak mengakses data ini")
	case errors.Is(err, ErrNotFound):
		msg := strings.TrimPrefix(err.Error(), ErrNotFound.Error()+": ")
		if msg == err.Error() {
			msg = "Data tidak ditemukan"
		}
		httpx.WriteError(w, http.StatusNotFound, "not_found", msg)
	case errors.Is(err, ErrNoVessel):
		httpx.WriteError(w, http.StatusBadRequest, "no_vessel", "Akun KKM belum ditugaskan ke kapal")
	default:
		httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "Terjadi kesalahan internal")
	}
}
