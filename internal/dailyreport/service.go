package dailyreport

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/diuk-solution/best-fleet/internal/audit"
	"github.com/diuk-solution/best-fleet/internal/auth"
	platformdb "github.com/diuk-solution/best-fleet/internal/platform/db"
	"github.com/diuk-solution/best-fleet/internal/pms"
)

var (
	ErrValidation = errors.New("validation")
	ErrForbidden  = errors.New("forbidden")
	ErrNotFound   = errors.New("not found")
	ErrNoVessel   = errors.New("no vessel assigned")
	ErrRHWarnings = errors.New("rh_warnings")
)

// RHWarningsError carries soft RH checks that require explicit confirmation.
type RHWarningsError struct {
	Warnings []string
}

func (e *RHWarningsError) Error() string {
	return ErrRHWarnings.Error() + ": " + strings.Join(e.Warnings, "; ")
}

func (e *RHWarningsError) Unwrap() error { return ErrRHWarnings }

type ItemInput struct {
	Code    string `json:"code"`
	Value   string `json:"value"`
	Remarks string `json:"remarks"`
}

type SubmitInput struct {
	VesselID          string      `json:"vessel_id"`
	ReportDate        string      `json:"report_date"` // YYYY-MM-DD (WIB calendar day)
	InspectorName     string      `json:"inspector_name"`
	CheckTime         string      `json:"check_time"`
	BargeName         string      `json:"barge_name"`
	OperationalStatus string      `json:"operational_status"`
	StatusMe          string      `json:"status_me"`
	StatusAe          string      `json:"status_ae"`
	StatusSteering    string      `json:"status_steering"`
	Remarks           string      `json:"remarks"`
	RhMeP             *string     `json:"rh_me_p"`
	RhMeS             *string     `json:"rh_me_s"`
	RhAe1             *string     `json:"rh_ae_1"` // AE/P on field form
	RhAe2             *string     `json:"rh_ae_2"` // AE/S on field form
	RhAe3             *string     `json:"rh_ae_3"` // unused on paper form; kept for schema compat
	Items             []ItemInput `json:"items"`
	ConfirmRHWarnings bool        `json:"confirm_rh_warnings"`
}

type ReportDetail struct {
	ID                string             `json:"id"`
	VesselID          string             `json:"vessel_id"`
	VesselName        string             `json:"vessel_name"`
	ReportDate        string             `json:"report_date"`
	InspectorName     string             `json:"inspector_name"`
	CheckTime         string             `json:"check_time"`
	BargeName         string             `json:"barge_name"`
	OperationalStatus string             `json:"operational_status"`
	StatusMe          string             `json:"status_me"`
	StatusAe          string             `json:"status_ae"`
	StatusSteering    string             `json:"status_steering"`
	Remarks           string             `json:"remarks"`
	RhMeP             *string            `json:"rh_me_p"`
	RhMeS             *string            `json:"rh_me_s"`
	RhAe1             *string            `json:"rh_ae_1"`
	RhAe2             *string            `json:"rh_ae_2"`
	RhAe3             *string            `json:"rh_ae_3"`
	SubmittedAt       time.Time          `json:"submitted_at"`
	UpdatedAt         time.Time          `json:"updated_at"`
	Items             []ReportDetailItem `json:"items"`
	Photos            []PhotoDTO         `json:"photos"`
}

type ReportDetailItem struct {
	Code    string `json:"code"`
	Label   string `json:"label"`
	Value   string `json:"value"`
	Remarks string `json:"remarks"`
}

type ReportSummary struct {
	ID                string    `json:"id"`
	VesselID          string    `json:"vessel_id"`
	VesselName        string    `json:"vessel_name"`
	ReportDate        string    `json:"report_date"`
	InspectorName     string    `json:"inspector_name"`
	OperationalStatus string    `json:"operational_status"`
	SubmittedAt       time.Time `json:"submitted_at"`
}

type MissingVessel struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type PreviousRH struct {
	ReportDate string  `json:"report_date"`
	RhMeP      *string `json:"rh_me_p"`
	RhMeS      *string `json:"rh_me_s"`
	RhAe1      *string `json:"rh_ae_1"`
	RhAe2      *string `json:"rh_ae_2"`
	RhAe3      *string `json:"rh_ae_3"`
}

// AfterSubmitHook dipanggil setelah Daily Report tersimpan (di luar transaksi submit).
// Dipakai untuk sinkron running hours ke PMS Engine — bukan centang tugas PMS.
type AfterSubmitHook func(ctx context.Context, vesselID, reportDate string) error

type Service struct {
	db          *sql.DB
	afterSubmit AfterSubmitHook
	uploadDir   string
}

func NewService(db *sql.DB) *Service { return &Service{db: db} }

func (s *Service) SetAfterSubmit(h AfterSubmitHook) { s.afterSubmit = h }

func (s *Service) q(tx platformdb.DBTX) (*Queries, error) {
	dq, ok := tx.(DBTX)
	if !ok {
		return nil, fmt.Errorf("unsupported db handle")
	}
	return New(dq), nil
}

func (s *Service) Submit(ctx context.Context, actor auth.Principal, in SubmitInput) (ReportDetail, error) {
	if actor.Role == auth.RoleKKM {
		if !contains(actor.VesselIDs, in.VesselID) {
			return ReportDetail{}, ErrForbidden
		}
	} else if actor.Role != auth.RoleAdmin {
		return ReportDetail{}, ErrForbidden
	}

	defs, err := s.ListActiveChecklistForVessel(ctx, in.VesselID)
	if err != nil {
		return ReportDetail{}, err
	}
	if err := validateSubmit(in, defs); err != nil {
		return ReportDetail{}, err
	}

	reportDate, err := time.ParseInLocation("2006-01-02", in.ReportDate, wib())
	if err != nil {
		return ReportDetail{}, fmt.Errorf("%w: tanggal laporan tidak valid", ErrValidation)
	}

	if msgs := validateRHFormats(in); len(msgs) > 0 {
		return ReportDetail{}, fmt.Errorf("%w: %s", ErrValidation, msgs[0])
	}
	warnings, err := s.checkRHWarnings(ctx, in.VesselID, reportDate, in)
	if err != nil {
		return ReportDetail{}, err
	}
	if len(warnings) > 0 && !in.ConfirmRHWarnings {
		return ReportDetail{}, &RHWarningsError{Warnings: warnings}
	}

	var reportID string
	err = platformdb.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		q, err := s.q(tx)
		if err != nil {
			return err
		}
		existing, err := q.GetDailyReportByVesselDate(ctx, GetDailyReportByVesselDateParams{
			VesselID:   in.VesselID,
			ReportDate: reportDate,
		})
		isUpdate := err == nil
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("get report: %w", err)
		}

		params := reportWriteParams(in, actor.UserID, reportDate)
		var row DailyReport
		if isUpdate {
			row, err = q.UpdateDailyReport(ctx, UpdateDailyReportParams{
				ID:                existing.ID,
				InspectorName:     params.InspectorName,
				CheckTime:         params.CheckTime,
				BargeName:         params.BargeName,
				OperationalStatus: params.OperationalStatus,
				StatusMe:          params.StatusMe,
				StatusAe:          params.StatusAe,
				StatusSteering:    params.StatusSteering,
				Remarks:           params.Remarks,
				RhMeP:             params.RhMeP,
				RhMeS:             params.RhMeS,
				RhAe1:             params.RhAe1,
				RhAe2:             params.RhAe2,
				RhAe3:             params.RhAe3,
				SubmittedBy:       params.SubmittedBy,
			})
			if err != nil {
				return fmt.Errorf("update report: %w", err)
			}
			if err := q.DeleteDailyReportItems(ctx, row.ID); err != nil {
				return fmt.Errorf("clear items: %w", err)
			}
		} else {
			row, err = q.InsertDailyReport(ctx, params)
			if err != nil {
				return fmt.Errorf("insert report: %w", err)
			}
		}
		reportID = row.ID

		for _, def := range defs {
			item := findItem(in.Items, def.Code)
			if _, err := q.InsertDailyReportItem(ctx, InsertDailyReportItemParams{
				DailyReportID: row.ID,
				ItemCode:      def.Code,
				ItemLabel:     def.Label,
				Value:         item.Value,
				Remarks:       strings.TrimSpace(item.Remarks),
				SortOrder:     int32(def.Order),
			}); err != nil {
				return fmt.Errorf("insert item %s: %w", def.Code, err)
			}
		}

		action := "daily_report.create"
		if isUpdate {
			action = "daily_report.update"
		}
		newVal, _ := json.Marshal(map[string]any{
			"vessel_id":          in.VesselID,
			"report_date":        in.ReportDate,
			"operational_status": in.OperationalStatus,
		})
		uid := actor.UserID
		return audit.Record(ctx, tx, audit.Entry{
			ActorUserID: &uid,
			ActorLabel:  actor.Username,
			Action:      action,
			EntityType:  "daily_report",
			EntityID:    row.ID,
			NewValue:    newVal,
			Source:      "api",
		})
	})
	if err != nil {
		return ReportDetail{}, err
	}
	if s.afterSubmit != nil {
		if hookErr := s.afterSubmit(ctx, in.VesselID, in.ReportDate); hookErr != nil {
			// RH sync gagal tidak membatalkan laporan yang sudah tersimpan.
			_ = hookErr
		}
	}
	return s.Get(ctx, actor, reportID)
}

func (s *Service) Get(ctx context.Context, actor auth.Principal, id string) (ReportDetail, error) {
	q, err := s.q(s.db)
	if err != nil {
		return ReportDetail{}, err
	}
	row, err := q.GetDailyReportByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ReportDetail{}, ErrNotFound
		}
		return ReportDetail{}, err
	}
	if actor.Role == auth.RoleKKM && !contains(actor.VesselIDs, row.VesselID) {
		return ReportDetail{}, ErrForbidden
	}
	items, err := q.ListDailyReportItems(ctx, id)
	if err != nil {
		return ReportDetail{}, err
	}
	detail := toDetail(row, items)
	photos, err := q.ListDailyReportPhotos(ctx, id)
	if err != nil {
		return ReportDetail{}, err
	}
	detail.Photos = make([]PhotoDTO, 0, len(photos))
	for _, p := range photos {
		detail.Photos = append(detail.Photos, PhotoDTO{
			ID: p.ID, OriginalName: p.OriginalName, ContentType: p.ContentType,
			SizeBytes: p.SizeBytes, URL: photoURL(id, p.ID),
		})
	}
	return detail, nil
}

func (s *Service) ListMine(ctx context.Context, actor auth.Principal, limit int32) ([]ReportSummary, error) {
	if actor.Role != auth.RoleKKM {
		return nil, ErrForbidden
	}
	if len(actor.VesselIDs) == 0 {
		return nil, ErrNoVessel
	}
	if limit <= 0 {
		limit = 30
	}
	q, err := s.q(s.db)
	if err != nil {
		return nil, err
	}
	// MVP: one vessel per KKM — use first assigned.
	rows, err := q.ListDailyReportsByVessel(ctx, ListDailyReportsByVesselParams{
		VesselID: actor.VesselIDs[0],
		Limit:    limit,
	})
	if err != nil {
		return nil, err
	}
	out := make([]ReportSummary, 0, len(rows))
	for _, r := range rows {
		out = append(out, ReportSummary{
			ID:                r.ID,
			VesselID:          r.VesselID,
			VesselName:        r.VesselName,
			ReportDate:        r.ReportDate.In(wib()).Format("2006-01-02"),
			InspectorName:     r.InspectorName,
			OperationalStatus: r.OperationalStatus,
			SubmittedAt:       r.SubmittedAt,
		})
	}
	return out, nil
}

func (s *Service) ListAdmin(ctx context.Context, actor auth.Principal, fromDate, toDate, vesselID, ops string, limit int32) ([]ReportSummary, error) {
	if actor.Role != auth.RoleAdmin {
		return nil, ErrForbidden
	}
	if limit <= 0 {
		limit = 50
	}
	loc := wib()
	if fromDate == "" {
		fromDate = time.Now().In(loc).AddDate(0, 0, -30).Format("2006-01-02")
	}
	if toDate == "" {
		toDate = time.Now().In(loc).Format("2006-01-02")
	}
	from, err := time.ParseInLocation("2006-01-02", fromDate, loc)
	if err != nil {
		return nil, fmt.Errorf("%w: from_date tidak valid", ErrValidation)
	}
	to, err := time.ParseInLocation("2006-01-02", toDate, loc)
	if err != nil {
		return nil, fmt.Errorf("%w: to_date tidak valid", ErrValidation)
	}
	q, err := s.q(s.db)
	if err != nil {
		return nil, err
	}
	var vesselPtr *string
	if vesselID != "" {
		vesselPtr = &vesselID
	}
	opsNull := sql.NullString{}
	if ops != "" {
		opsNull = sql.NullString{String: ops, Valid: true}
	}
	rows, err := q.ListDailyReportsAdmin(ctx, ListDailyReportsAdminParams{
		FromDate:          from,
		ToDate:            to,
		VesselID:          vesselPtr,
		OperationalStatus: opsNull,
		RowLimit:          limit,
	})
	if err != nil {
		return nil, err
	}
	out := make([]ReportSummary, 0, len(rows))
	for _, r := range rows {
		out = append(out, ReportSummary{
			ID:                r.ID,
			VesselID:          r.VesselID,
			VesselName:        r.VesselName,
			ReportDate:        r.ReportDate.In(loc).Format("2006-01-02"),
			InspectorName:     r.InspectorName,
			OperationalStatus: r.OperationalStatus,
			SubmittedAt:       r.SubmittedAt,
		})
	}
	return out, nil
}

func (s *Service) MissingToday(ctx context.Context, actor auth.Principal) ([]MissingVessel, error) {
	if actor.Role != auth.RoleAdmin {
		return nil, ErrForbidden
	}
	q, err := s.q(s.db)
	if err != nil {
		return nil, err
	}
	today := time.Now().In(wib())
	day := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, wib())
	vessels, err := q.ListActiveVessels(ctx)
	if err != nil {
		return nil, err
	}
	reported, err := q.ListVesselIDsReportedOnDate(ctx, day)
	if err != nil {
		return nil, err
	}
	seen := map[string]struct{}{}
	for _, id := range reported {
		seen[id] = struct{}{}
	}
	var missing []MissingVessel
	for _, v := range vessels {
		if _, ok := seen[v.ID]; !ok {
			missing = append(missing, MissingVessel{ID: v.ID, Name: v.Name})
		}
	}
	return missing, nil
}

func (s *Service) GetPreviousRH(ctx context.Context, actor auth.Principal, vesselID, reportDateStr string) (*PreviousRH, error) {
	if actor.Role == auth.RoleKKM {
		if !contains(actor.VesselIDs, vesselID) {
			return nil, ErrForbidden
		}
	} else if actor.Role != auth.RoleAdmin {
		return nil, ErrForbidden
	}
	reportDate, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(reportDateStr), wib())
	if err != nil {
		return nil, fmt.Errorf("%w: tanggal tidak valid", ErrValidation)
	}
	q, err := s.q(s.db)
	if err != nil {
		return nil, err
	}
	row, err := q.GetPreviousDailyRH(ctx, GetPreviousDailyRHParams{
		VesselID: vesselID, ReportDate: reportDate,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &PreviousRH{
		ReportDate: row.ReportDate.In(wib()).Format("2006-01-02"),
		RhMeP:      strPtr(row.RhMeP),
		RhMeS:      strPtr(row.RhMeS),
		RhAe1:      strPtr(row.RhAe1),
		RhAe2:      strPtr(row.RhAe2),
		RhAe3:      strPtr(row.RhAe3),
	}, nil
}

// ListVesselRHInRange returns RH columns from daily reports in [from, to] (WIB calendar days).
func (s *Service) ListVesselRHInRange(ctx context.Context, vesselID string, from, to time.Time) ([]pms.VesselRHDaySnapshot, error) {
	q, err := s.q(s.db)
	if err != nil {
		return nil, err
	}
	fromDay := time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, wib())
	toDay := time.Date(to.Year(), to.Month(), to.Day(), 0, 0, 0, 0, wib())
	rows, err := q.ListDailyRHByVesselDateRange(ctx, ListDailyRHByVesselDateRangeParams{
		VesselID: vesselID, ReportDate: fromDay, ReportDate_2: toDay,
	})
	if err != nil {
		return nil, err
	}
	out := make([]pms.VesselRHDaySnapshot, 0, len(rows))
	for _, row := range rows {
		out = append(out, pms.VesselRHDaySnapshot{
			Date:  row.ReportDate.In(wib()).Format("2006-01-02"),
			RhMeP: strPtr(row.RhMeP),
			RhMeS: strPtr(row.RhMeS),
			RhAe1: strPtr(row.RhAe1),
			RhAe2: strPtr(row.RhAe2),
			RhAe3: strPtr(row.RhAe3),
		})
	}
	return out, nil
}

// CurrentRH returns the latest RH for a PMS equipment slot (implements pms.CurrentRHReader).
// kind: MAIN_ENGINE | AUX_ENGINE; position: PORT | STARBOARD | NO_1 | NO_2 | NO_3.
func (s *Service) CurrentRH(ctx context.Context, vesselID, kind, position string) (*float64, error) {
	q, err := s.q(s.db)
	if err != nil {
		return nil, err
	}
	row, err := q.GetLatestDailyRH(ctx, vesselID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	var raw sql.NullString
	switch kind {
	case "MAIN_ENGINE":
		switch position {
		case "PORT":
			raw = row.RhMeP
		case "STARBOARD":
			raw = row.RhMeS
		default:
			return nil, nil
		}
	case "AUX_ENGINE":
		switch position {
		case "NO_1":
			raw = row.RhAe1
		case "NO_2":
			raw = row.RhAe2
		case "NO_3":
			raw = row.RhAe3
		default:
			return nil, nil
		}
	default:
		return nil, nil
	}
	if !raw.Valid || strings.TrimSpace(raw.String) == "" {
		return nil, nil
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(raw.String), 64)
	if err != nil {
		return nil, nil
	}
	return &v, nil
}

func (s *Service) checkRHWarnings(ctx context.Context, vesselID string, reportDate time.Time, in SubmitInput) ([]string, error) {
	q, err := s.q(s.db)
	if err != nil {
		return nil, err
	}
	prev, err := q.GetPreviousDailyRH(ctx, GetPreviousDailyRHParams{
		VesselID: vesselID, ReportDate: reportDate,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	days := reportDate.Sub(prev.ReportDate.In(wib())).Hours() / 24
	if days < 1 {
		days = 1
	}
	maxDelta := days * 24
	prevDate := prev.ReportDate.In(wib()).Format("2006-01-02")
	var warnings []string
	checks := []struct {
		label string
		curr  *string
		prev  sql.NullString
	}{
		{"ME/P", in.RhMeP, prev.RhMeP},
		{"ME/S", in.RhMeS, prev.RhMeS},
		{"AE/P", in.RhAe1, prev.RhAe1},
		{"AE/S", in.RhAe2, prev.RhAe2},
	}
	for _, c := range checks {
		currVal, okCurr := parseRHOptional(c.curr)
		if !okCurr {
			continue
		}
		if !c.prev.Valid || strings.TrimSpace(c.prev.String) == "" {
			continue
		}
		prevVal, err := parseRHRequired(c.prev.String)
		if err != nil {
			continue
		}
		delta := currVal - prevVal
		if delta < -0.001 {
			warnings = append(warnings, fmt.Sprintf(
				"%s turun dari %.1f (%s) ke %.1f — biasanya RH tidak boleh turun",
				c.label, prevVal, prevDate, currVal,
			))
		} else if delta > maxDelta+0.001 {
			warnings = append(warnings, fmt.Sprintf(
				"%s naik %.1f jam dari %.1f (%s) ke %.1f — melebihi batas wajar %.0f jam (%.0f hari)",
				c.label, delta, prevVal, prevDate, currVal, maxDelta, days,
			))
		}
	}
	return warnings, nil
}

func validateRHFormats(in SubmitInput) []string {
	var out []string
	for _, c := range []struct {
		label string
		v     *string
	}{
		{"ME/P", in.RhMeP},
		{"ME/S", in.RhMeS},
		{"AE/P", in.RhAe1},
		{"AE/S", in.RhAe2},
		{"AE3", in.RhAe3},
	} {
		if c.v == nil || strings.TrimSpace(*c.v) == "" {
			continue
		}
		if _, err := parseRHRequired(*c.v); err != nil {
			out = append(out, fmt.Sprintf("%s: angka running hours tidak valid", c.label))
		}
	}
	return out
}

func parseRHOptional(v *string) (float64, bool) {
	if v == nil || strings.TrimSpace(*v) == "" {
		return 0, false
	}
	n, err := parseRHRequired(*v)
	if err != nil {
		return 0, false
	}
	return n, true
}

func parseRHRequired(raw string) (float64, error) {
	s := strings.TrimSpace(raw)
	s = strings.ReplaceAll(s, ",", ".")
	n, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, err
	}
	if n < 0 {
		return 0, fmt.Errorf("negative")
	}
	return n, nil
}

func validateSubmit(in SubmitInput, defs []ChecklistItemDef) error {
	if strings.TrimSpace(in.VesselID) == "" {
		return fmt.Errorf("%w: kapal wajib dipilih", ErrValidation)
	}
	if strings.TrimSpace(in.InspectorName) == "" {
		return fmt.Errorf("%w: nama pemeriksa wajib diisi", ErrValidation)
	}
	if !oneOf(in.OperationalStatus, "bisa_berlayar", "perlu_pemeriksaan", "tidak_bisa_berlayar") {
		return fmt.Errorf("%w: status operasional tidak valid", ErrValidation)
	}
	for _, st := range []string{in.StatusMe, in.StatusAe, in.StatusSteering} {
		if !oneOf(st, "baik", "kurang_baik") {
			return fmt.Errorf("%w: status mesin tidak valid", ErrValidation)
		}
	}
	if len(defs) == 0 {
		return fmt.Errorf("%w: checklist kapal kosong — hubungi admin", ErrValidation)
	}
	if len(in.Items) != len(defs) {
		return fmt.Errorf("%w: checklist harus %d item", ErrValidation, len(defs))
	}
	byCode := map[string]ChecklistItemDef{}
	for _, def := range defs {
		byCode[def.Code] = def
	}
	seen := map[string]bool{}
	for _, it := range in.Items {
		def, ok := byCode[it.Code]
		if !ok {
			return fmt.Errorf("%w: item checklist tidak dikenal", ErrValidation)
		}
		if seen[it.Code] {
			return fmt.Errorf("%w: item %s duplikat", ErrValidation, def.Label)
		}
		seen[it.Code] = true
		if !oneOf(it.Value, "baik", "kurang_baik") {
			return fmt.Errorf("%w: nilai %s tidak valid", ErrValidation, def.Label)
		}
		if it.Value == "kurang_baik" && strings.TrimSpace(it.Remarks) == "" {
			return fmt.Errorf("%w: isi catatan untuk item %s yang Kurang Baik", ErrValidation, def.Label)
		}
	}
	for _, def := range defs {
		if !seen[def.Code] {
			return fmt.Errorf("%w: item %s belum diisi", ErrValidation, def.Label)
		}
	}
	return nil
}

func reportWriteParams(in SubmitInput, userID string, reportDate time.Time) InsertDailyReportParams {
	return InsertDailyReportParams{
		VesselID:          in.VesselID,
		ReportDate:        reportDate,
		InspectorName:     strings.TrimSpace(in.InspectorName),
		CheckTime:         strings.TrimSpace(in.CheckTime),
		BargeName:         strings.TrimSpace(in.BargeName),
		OperationalStatus: in.OperationalStatus,
		StatusMe:          in.StatusMe,
		StatusAe:          in.StatusAe,
		StatusSteering:    in.StatusSteering,
		Remarks:           strings.TrimSpace(in.Remarks),
		RhMeP:             nullStr(in.RhMeP),
		RhMeS:             nullStr(in.RhMeS),
		RhAe1:             nullStr(in.RhAe1),
		RhAe2:             nullStr(in.RhAe2),
		RhAe3:             nullStr(in.RhAe3),
		SubmittedBy:       userID,
	}
}

func toDetail(row GetDailyReportByIDRow, items []DailyReportItem) ReportDetail {
	out := ReportDetail{
		ID:                row.ID,
		VesselID:          row.VesselID,
		VesselName:        row.VesselName,
		ReportDate:        row.ReportDate.In(wib()).Format("2006-01-02"),
		InspectorName:     row.InspectorName,
		CheckTime:         row.CheckTime,
		BargeName:         row.BargeName,
		OperationalStatus: row.OperationalStatus,
		StatusMe:          row.StatusMe,
		StatusAe:          row.StatusAe,
		StatusSteering:    row.StatusSteering,
		Remarks:           row.Remarks,
		RhMeP:             strPtr(row.RhMeP),
		RhMeS:             strPtr(row.RhMeS),
		RhAe1:             strPtr(row.RhAe1),
		RhAe2:             strPtr(row.RhAe2),
		RhAe3:             strPtr(row.RhAe3),
		SubmittedAt:       row.SubmittedAt,
		UpdatedAt:         row.UpdatedAt,
	}
	for _, it := range items {
		out.Items = append(out.Items, ReportDetailItem{
			Code: it.ItemCode, Label: it.ItemLabel, Value: it.Value, Remarks: it.Remarks,
		})
	}
	return out
}

func findItem(items []ItemInput, code string) ItemInput {
	for _, it := range items {
		if it.Code == code {
			return it
		}
	}
	return ItemInput{Code: code, Value: "baik"}
}

func nullStr(v *string) sql.NullString {
	if v == nil || strings.TrimSpace(*v) == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: strings.TrimSpace(*v), Valid: true}
}

func strPtr(v sql.NullString) *string {
	if !v.Valid {
		return nil
	}
	s := v.String
	return &s
}

func oneOf(v string, opts ...string) bool {
	for _, o := range opts {
		if v == o {
			return true
		}
	}
	return false
}

func contains(ids []string, id string) bool {
	for _, x := range ids {
		if x == id {
			return true
		}
	}
	return false
}

func wib() *time.Location {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.FixedZone("WIB", 7*3600)
	}
	return loc
}
