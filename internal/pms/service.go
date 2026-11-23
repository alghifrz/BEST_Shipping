package pms

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/diuk-solution/best-fleet/internal/audit"
	"github.com/diuk-solution/best-fleet/internal/auth"
	platformdb "github.com/diuk-solution/best-fleet/internal/platform/db"
)

const (
	StatusCreated   = "created"
	StatusPartial   = "partial"
	StatusSubmitted = "submitted"
	ItemPending     = "pending"
	ItemDone        = "done"
	NotifyKindPMS          = "pms_monthly"
	NotifyKindReminder     = "pms_reminder"
	NotifyKindDailyMissing = "daily_missing"
)

var (
	ErrValidation = errors.New("validation")
	ErrForbidden  = errors.New("forbidden")
	ErrNotFound   = errors.New("not found")
)

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service { return &Service{db: db} }

func (s *Service) q(tx platformdb.DBTX) (*Queries, error) {
	pq, ok := tx.(DBTX)
	if !ok {
		return nil, fmt.Errorf("unsupported db handle")
	}
	return New(pq), nil
}

func (s *Service) SeedTemplates(ctx context.Context) error {
	q, err := s.q(s.db)
	if err != nil {
		return err
	}
	// Nonaktifkan template lama sebelum upsert Engine + Deck bulanan.
	if err := q.DeactivateAllTaskTemplates(ctx); err != nil {
		return fmt.Errorf("deactivate templates: %w", err)
	}
	for _, t := range DefaultMonthlyTemplates {
		if _, err := q.UpsertTaskTemplate(ctx, UpsertTaskTemplateParams{
			Code: t.Code, Title: t.Title, SortOrder: t.Order, IsActive: true, Department: t.Department,
		}); err != nil {
			return fmt.Errorf("upsert template %s: %w", t.Code, err)
		}
	}
	return nil
}

type GenerateResult struct {
	Period           string `json:"period"`
	ChecklistsUpsert int    `json:"checklists_upsert"`
	Notifications    int    `json:"notifications"`
}

// GenerateMonthly creates Engine + Deck checklists per active KKM vessel (and one notification each).
// Idempotent via unique (vessel, period, department).
func (s *Service) GenerateMonthly(ctx context.Context, period string) (GenerateResult, error) {
	period, err := normalizePeriod(period)
	if err != nil {
		return GenerateResult{}, err
	}
	q, err := s.q(s.db)
	if err != nil {
		return GenerateResult{}, err
	}
	assignments, err := q.ListActiveKKMVesselAssignments(ctx)
	if err != nil {
		return GenerateResult{}, err
	}

	out := GenerateResult{Period: period}
	departments := []string{DeptEngine, DeptDeck}

	for _, a := range assignments {
		if err := s.EnsureVesselPMSTasks(ctx, a.VesselID); err != nil {
			return GenerateResult{}, err
		}
		for _, dept := range departments {
			deptTasks, err := s.activeTasksForVesselDept(ctx, a.VesselID, dept)
			if err != nil {
				return GenerateResult{}, err
			}
			if len(deptTasks) == 0 {
				continue
			}
			err = platformdb.WithTx(ctx, s.db, func(tx *sql.Tx) error {
				tq, err := s.q(tx)
				if err != nil {
					return err
				}
				row, err := tq.InsertChecklist(ctx, InsertChecklistParams{
					VesselID: a.VesselID, Period: period, Department: dept,
				})
				created := err == nil
				var checklistID, status string
				if errors.Is(err, sql.ErrNoRows) {
					existing, gerr := tq.GetChecklistByVesselPeriodDept(ctx, GetChecklistByVesselPeriodDeptParams{
						VesselID: a.VesselID, Period: period, Department: dept,
					})
					if gerr != nil {
						return gerr
					}
					checklistID = existing.ID
					status = existing.Status
				} else if err != nil {
					return err
				} else {
					checklistID = row.ID
					status = row.Status
				}
				if created {
					out.ChecklistsUpsert++
					_ = audit.Record(ctx, tx, audit.Entry{
						ActorLabel: "scheduler",
						Action:     "pms_checklist.create",
						EntityType: "pms_checklist",
						EntityID:   checklistID,
						NewValue: mustJSON(map[string]any{
							"vessel_id": a.VesselID, "period": period, "department": dept,
						}),
						Source: "worker",
					})
				}
				if status != StatusSubmitted {
					if err := tq.DeleteInactiveChecklistItems(ctx, checklistID); err != nil {
						return err
					}
					for _, tmpl := range deptTasks {
						if _, err := tq.InsertChecklistItem(ctx, InsertChecklistItemParams{
							ChecklistID:  checklistID,
							TemplateCode: tmpl.Code,
							Title:        tmpl.Title,
							SortOrder:    tmpl.Order,
						}); err != nil && !errors.Is(err, sql.ErrNoRows) {
							return err
						}
					}
				}

				title := fmt.Sprintf("Checklist PMS %s · %s", DepartmentLabel(dept), period)
				body := fmt.Sprintf(
					"Isi checklist PMS %s untuk %s (periode %s).",
					DepartmentLabel(dept), a.VesselName, period,
				)
				if _, err := tq.UpsertPMSNotification(ctx, UpsertPMSNotificationParams{
					RecipientUserID: a.UserID,
					Title:           title,
					Body:            body,
					Period:          period,
					Department:      dept,
					RefID:           &checklistID,
				}); err != nil {
					return err
				}
				out.Notifications++
				return nil
			})
			if err != nil {
				return out, err
			}
		}
	}
	return out, nil
}

type ItemInput struct {
	ID     string  `json:"id"`
	Status string  `json:"status"`
	DoneOn *string `json:"done_on"`
	Notes  string  `json:"notes"`
}

type SubmitInput struct {
	Items []ItemInput `json:"items"`
}

type ChecklistDetail struct {
	ID          string          `json:"id"`
	VesselID    string          `json:"vessel_id"`
	VesselName  string          `json:"vessel_name"`
	Period      string          `json:"period"`
	Department  string          `json:"department"`
	Status      string          `json:"status"`
	CreatedAt   time.Time       `json:"created_at"`
	SubmittedAt *time.Time      `json:"submitted_at"`
	Items       []ChecklistItem `json:"items"`
	// Running hours — hanya Engine; diisi dari Daily Report (bukan tugas checklist).
	RunningHours *RunningHoursDTO `json:"running_hours,omitempty"`
}

type RunningHoursDTO struct {
	RhMeP      *string `json:"rh_me_p"`
	RhMeS      *string `json:"rh_me_s"`
	RhAe1      *string `json:"rh_ae_1"`
	RhAe2      *string `json:"rh_ae_2"`
	RhAe3      *string `json:"rh_ae_3"`
	SyncedFrom *string `json:"synced_from"` // YYYY-MM-DD sumber Daily Report
}

type ChecklistItem struct {
	ID     string  `json:"id"`
	Code   string  `json:"code"`
	Title  string  `json:"title"`
	Status string  `json:"status"`
	DoneOn *string `json:"done_on"`
	Notes  string  `json:"notes"`
	Order  int32   `json:"order"`
}

type ChecklistSummary struct {
	ID         string `json:"id"`
	VesselID   string `json:"vessel_id"`
	VesselName string `json:"vessel_name"`
	Period     string `json:"period"`
	Department string `json:"department"`
	Status     string `json:"status"`
	ItemCount  int32  `json:"item_count"`
	DoneCount  int32  `json:"done_count"`
}

type NotificationDTO struct {
	ID        string    `json:"id"`
	Kind      string    `json:"kind"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Period    string    `json:"period"`
	RefType   string    `json:"ref_type"`
	RefID     *string   `json:"ref_id"`
	IsRead    bool      `json:"is_read"`
	CreatedAt time.Time `json:"created_at"`
}

func (s *Service) GetChecklist(ctx context.Context, actor auth.Principal, id string) (ChecklistDetail, error) {
	q, err := s.q(s.db)
	if err != nil {
		return ChecklistDetail{}, err
	}
	row, err := q.GetChecklistByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ChecklistDetail{}, ErrNotFound
		}
		return ChecklistDetail{}, err
	}
	if actor.Role == auth.RoleKKM && !contains(actor.VesselIDs, row.VesselID) {
		return ChecklistDetail{}, ErrForbidden
	}
	// Tarik RH terbaru dari Daily Report saat membuka checklist Engine.
	if row.Department == DeptEngine {
		_ = s.SyncRunningHours(ctx, row.VesselID, row.Period)
		row, err = q.GetChecklistByID(ctx, id)
		if err != nil {
			return ChecklistDetail{}, err
		}
	}
	items, err := q.ListChecklistItems(ctx, id)
	if err != nil {
		return ChecklistDetail{}, err
	}
	return toDetail(row, items), nil
}

// SyncRunningHours menyalin RH kumulatif terakhir dari Daily Report ke checklist Engine
// untuk kapal+periode. Tidak menyentuh item tugas PMS.
func (s *Service) SyncRunningHours(ctx context.Context, vesselID, periodOrDate string) error {
	period := strings.TrimSpace(periodOrDate)
	if len(period) >= 7 {
		period = period[:7]
	}
	period, err := normalizePeriod(period)
	if err != nil {
		return err
	}
	if strings.TrimSpace(vesselID) == "" {
		return fmt.Errorf("%w: vessel_id wajib", ErrValidation)
	}
	q, err := s.q(s.db)
	if err != nil {
		return err
	}
	cl, err := q.GetChecklistByVesselPeriodDept(ctx, GetChecklistByVesselPeriodDeptParams{
		VesselID: vesselID, Period: period, Department: DeptEngine,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil // belum ada checklist Engine bulan ini — tidak apa-apa
		}
		return err
	}
	fromDate, toDate, err := periodDateRange(period)
	if err != nil {
		return err
	}
	rh, err := q.GetLatestDailyRHForPeriod(ctx, GetLatestDailyRHForPeriodParams{
		VesselID: vesselID, FromDate: fromDate, ToDate: toDate,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return err
	}
	_, err = q.UpdateChecklistRunningHours(ctx, UpdateChecklistRunningHoursParams{
		ID:           cl.ID,
		RhMeP:        rh.RhMeP,
		RhMeS:        rh.RhMeS,
		RhAe1:        rh.RhAe1,
		RhAe2:        rh.RhAe2,
		RhAe3:        rh.RhAe3,
		RhSyncedFrom: sql.NullTime{Time: rh.ReportDate, Valid: true},
	})
	return err
}

func (s *Service) ListMine(ctx context.Context, actor auth.Principal, limit int32) ([]ChecklistSummary, error) {
	if actor.Role != auth.RoleKKM {
		return nil, ErrForbidden
	}
	if len(actor.VesselIDs) == 0 {
		return nil, fmt.Errorf("%w: belum ditugaskan ke kapal", ErrValidation)
	}
	if limit <= 0 {
		limit = 24
	}
	q, err := s.q(s.db)
	if err != nil {
		return nil, err
	}
	// Ambil dari semua kapal yang ditugaskan (bukan hanya kapal pertama).
	perVessel := limit
	if n := int32(len(actor.VesselIDs)); n > 1 {
		perVessel = (limit / n) + 4
	}
	out := make([]ChecklistSummary, 0, int(limit))
	for _, vesselID := range actor.VesselIDs {
		rows, err := q.ListChecklistsByVessel(ctx, ListChecklistsByVesselParams{
			VesselID: vesselID,
			Limit:    perVessel,
		})
		if err != nil {
			return nil, err
		}
		for _, r := range rows {
			out = append(out, ChecklistSummary{
				ID: r.ID, VesselID: r.VesselID, VesselName: r.VesselName,
				Period: r.Period, Department: r.Department, Status: r.Status,
				ItemCount: r.ItemCount, DoneCount: r.DoneCount,
			})
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Period != out[j].Period {
			return out[i].Period > out[j].Period
		}
		if out[i].VesselName != out[j].VesselName {
			return out[i].VesselName < out[j].VesselName
		}
		return out[i].Department < out[j].Department
	})
	if int32(len(out)) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (s *Service) ListAdmin(ctx context.Context, actor auth.Principal, period string) ([]ChecklistSummary, error) {
	if actor.Role != auth.RoleAdmin {
		return nil, ErrForbidden
	}
	period, err := normalizePeriod(period)
	if err != nil {
		return nil, err
	}
	q, err := s.q(s.db)
	if err != nil {
		return nil, err
	}
	rows, err := q.ListChecklistsByPeriod(ctx, period)
	if err != nil {
		return nil, err
	}
	out := make([]ChecklistSummary, 0, len(rows))
	for _, r := range rows {
		out = append(out, ChecklistSummary{
			ID: r.ID, VesselID: r.VesselID, VesselName: r.VesselName,
			Period: r.Period, Department: r.Department, Status: r.Status,
			ItemCount: r.ItemCount, DoneCount: r.DoneCount,
		})
	}
	return out, nil
}

type RecapCell struct {
	ChecklistID string `json:"checklist_id"`
	Status      string `json:"status"`
	Actual      int32  `json:"actual"`
	Plan        int32  `json:"plan"`
	Percent     int    `json:"percent"`
}

type RecapRow struct {
	VesselID   string       `json:"vessel_id"`
	VesselName string       `json:"vessel_name"`
	Department string       `json:"department"`
	Months     []*RecapCell `json:"months"` // index 0=Jan … 11=Dec; nil = belum ada
}

type YearRecap struct {
	Year int        `json:"year"`
	Rows []RecapRow `json:"rows"`
}

func (s *Service) YearRecap(ctx context.Context, actor auth.Principal, year string) (YearRecap, error) {
	if actor.Role != auth.RoleAdmin {
		return YearRecap{}, ErrForbidden
	}
	y, err := normalizeYear(year)
	if err != nil {
		return YearRecap{}, err
	}
	q, err := s.q(s.db)
	if err != nil {
		return YearRecap{}, err
	}
	vessels, err := q.ListActiveVesselsForPMS(ctx)
	if err != nil {
		return YearRecap{}, err
	}
	checks, err := q.ListChecklistsByYear(ctx, fmt.Sprintf("%04d", y))
	if err != nil {
		return YearRecap{}, err
	}

	type rowKey struct{ vesselID, dept string }
	byKey := map[rowKey][12]*RecapCell{}
	for _, c := range checks {
		monthIdx := -1
		if len(c.Period) >= 7 {
			var m int
			if _, err := fmt.Sscanf(c.Period[5:7], "%d", &m); err == nil && m >= 1 && m <= 12 {
				monthIdx = m - 1
			}
		}
		if monthIdx < 0 {
			continue
		}
		pct := 0
		if c.ItemCount > 0 {
			pct = int((int64(c.DoneCount) * 100) / int64(c.ItemCount))
		}
		cell := &RecapCell{
			ChecklistID: c.ID,
			Status:      c.Status,
			Actual:      c.DoneCount,
			Plan:        c.ItemCount,
			Percent:     pct,
		}
		key := rowKey{vesselID: c.VesselID, dept: c.Department}
		months := byKey[key]
		months[monthIdx] = cell
		byKey[key] = months
	}

	depts := []string{DeptEngine, DeptDeck}
	rows := make([]RecapRow, 0, len(vessels)*len(depts))
	for _, v := range vessels {
		for _, dept := range depts {
			months := byKey[rowKey{vesselID: v.ID, dept: dept}]
			outMonths := make([]*RecapCell, 12)
			copy(outMonths, months[:])
			rows = append(rows, RecapRow{
				VesselID:   v.ID,
				VesselName: v.Name,
				Department: dept,
				Months:     outMonths,
			})
		}
	}
	return YearRecap{Year: y, Rows: rows}, nil
}

func (s *Service) Submit(ctx context.Context, actor auth.Principal, id string, in SubmitInput) (ChecklistDetail, error) {
	detail, err := s.GetChecklist(ctx, actor, id)
	if err != nil {
		return ChecklistDetail{}, err
	}
	if actor.Role != auth.RoleKKM && actor.Role != auth.RoleAdmin {
		return ChecklistDetail{}, ErrForbidden
	}
	if actor.Role == auth.RoleAdmin {
		return ChecklistDetail{}, fmt.Errorf("%w: admin hanya dapat melihat checklist", ErrForbidden)
	}
	if len(in.Items) == 0 {
		return ChecklistDetail{}, fmt.Errorf("%w: item wajib diisi", ErrValidation)
	}
	correcting := detail.Status == StatusSubmitted

	err = platformdb.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		q, err := s.q(tx)
		if err != nil {
			return err
		}
		done := 0
		for _, it := range in.Items {
			if !oneOf(it.Status, ItemPending, ItemDone) {
				return fmt.Errorf("%w: status item tidak valid", ErrValidation)
			}
			var doneOn sql.NullTime
			if it.Status == ItemDone {
				if it.DoneOn == nil || strings.TrimSpace(*it.DoneOn) == "" {
					return fmt.Errorf("%w: tanggal pengerjaan wajib untuk item yang sudah dikerjakan", ErrValidation)
				}
				d, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(*it.DoneOn), wib())
				if err != nil {
					return fmt.Errorf("%w: tanggal pengerjaan tidak valid", ErrValidation)
				}
				doneOn = sql.NullTime{Time: d, Valid: true}
				done++
			}
			if _, err := q.UpdateChecklistItem(ctx, UpdateChecklistItemParams{
				ID: it.ID, Status: it.Status, DoneOn: doneOn,
				Notes: strings.TrimSpace(it.Notes), ChecklistID: id,
			}); err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					return fmt.Errorf("%w: item tidak ditemukan", ErrValidation)
				}
				return err
			}
		}
		status := StatusPartial
		var submittedAt sql.NullTime
		var submittedBy *string
		if done == len(in.Items) {
			status = StatusSubmitted
			now := time.Now()
			submittedAt = sql.NullTime{Time: now, Valid: true}
			uid := actor.UserID
			submittedBy = &uid
		} else if done == 0 {
			status = StatusCreated
		}
		if _, err := q.UpdateChecklistStatus(ctx, UpdateChecklistStatusParams{
			ID: id, Status: status, SubmittedAt: submittedAt, SubmittedBy: submittedBy,
		}); err != nil {
			return err
		}
		uid := actor.UserID
		action := "pms_checklist.submit"
		if correcting {
			action = "pms_checklist.correct"
		}
		return audit.Record(ctx, tx, audit.Entry{
			ActorUserID: &uid,
			ActorLabel:  actor.Username,
			Action:      action,
			EntityType:  "pms_checklist",
			EntityID:    id,
			NewValue:    mustJSON(map[string]any{"status": status, "done": done, "total": len(in.Items)}),
			Source:      "api",
		})
	})
	if err != nil {
		return ChecklistDetail{}, err
	}
	return s.GetChecklist(ctx, actor, id)
}

// EnsureReminders upserts in-app reminders for unfinished PMS checklists and missing daily reports.
func (s *Service) EnsureReminders(ctx context.Context, actor auth.Principal) error {
	if actor.Role != auth.RoleKKM || len(actor.VesselIDs) == 0 {
		return nil
	}
	q, err := s.q(s.db)
	if err != nil {
		return err
	}
	period := CurrentPeriod()
	for _, vesselID := range actor.VesselIDs {
		open, err := q.ListOpenChecklistsByVesselPeriod(ctx, ListOpenChecklistsByVesselPeriodParams{
			VesselID: vesselID, Period: period,
		})
		if err != nil {
			return err
		}
		for _, c := range open {
			title := fmt.Sprintf("Pengingat PMS %s · %s", DepartmentLabel(c.Department), period)
			body := fmt.Sprintf(
				"Checklist %s untuk %s belum selesai. Lanjutkan pengisian.",
				DepartmentLabel(c.Department), c.VesselName,
			)
			id := c.ID
			if _, err := q.UpsertPMSReminder(ctx, UpsertPMSReminderParams{
				RecipientUserID: actor.UserID,
				Title:           title,
				Body:            body,
				Period:          period,
				Department:      c.Department,
				RefID:           &id,
			}); err != nil {
				return err
			}
		}
	}
	return s.EnsureDailyMissingReminders(ctx, actor)
}

// EnsureDailyMissingReminders upserts pengingat bila KKM belum kirim laporan harian hari ini (WIB).
func (s *Service) EnsureDailyMissingReminders(ctx context.Context, actor auth.Principal) error {
	if actor.Role != auth.RoleKKM || len(actor.VesselIDs) == 0 {
		return nil
	}
	q, err := s.q(s.db)
	if err != nil {
		return err
	}
	now := time.Now().In(wib())
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, wib())
	period := today.Format("2006-01-02")
	for _, vesselID := range actor.VesselIDs {
		exists, err := q.DailyReportExistsOnDate(ctx, DailyReportExistsOnDateParams{
			VesselID: vesselID, ReportDate: today,
		})
		if err != nil {
			return err
		}
		if exists {
			_ = q.MarkDailyMissingRead(ctx, MarkDailyMissingReadParams{
				Period: period, Department: vesselID,
			})
			continue
		}
		v, err := q.GetVesselForPMS(ctx, vesselID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				continue
			}
			return err
		}
		title := fmt.Sprintf("Belum lapor harian · %s", period)
		body := fmt.Sprintf(
			"Laporan cek harian untuk %s hari ini (%s) belum dikirim. Isi sekarang.",
			v.Name, period,
		)
		if _, err := q.UpsertDailyMissingReminder(ctx, UpsertDailyMissingReminderParams{
			RecipientUserID: actor.UserID,
			Title:           title,
			Body:            body,
			Period:          period,
			Department:      vesselID,
		}); err != nil {
			return err
		}
	}
	return nil
}

// DismissDailyMissing menandai pengingat belum-lapor sebagai dibaca setelah laporan tersimpan.
func (s *Service) DismissDailyMissing(ctx context.Context, vesselID, reportDate string) error {
	q, err := s.q(s.db)
	if err != nil {
		return err
	}
	return q.MarkDailyMissingRead(ctx, MarkDailyMissingReadParams{
		Period: strings.TrimSpace(reportDate), Department: vesselID,
	})
}

func (s *Service) ListNotifications(ctx context.Context, actor auth.Principal, limit int32) ([]NotificationDTO, error) {
	if limit <= 0 {
		limit = 30
	}
	_ = s.EnsureReminders(ctx, actor)
	q, err := s.q(s.db)
	if err != nil {
		return nil, err
	}
	rows, err := q.ListNotificationsByUser(ctx, ListNotificationsByUserParams{
		RecipientUserID: actor.UserID, Limit: limit,
	})
	if err != nil {
		return nil, err
	}
	out := make([]NotificationDTO, 0, len(rows))
	for _, n := range rows {
		out = append(out, NotificationDTO{
			ID: n.ID, Kind: n.Kind, Title: n.Title, Body: n.Body, Period: n.Period,
			RefType: n.RefType, RefID: n.RefID, IsRead: n.IsRead, CreatedAt: n.CreatedAt,
		})
	}
	return out, nil
}

func (s *Service) MarkRead(ctx context.Context, actor auth.Principal, id string) (NotificationDTO, error) {
	q, err := s.q(s.db)
	if err != nil {
		return NotificationDTO{}, err
	}
	n, err := q.MarkNotificationRead(ctx, MarkNotificationReadParams{ID: id, RecipientUserID: actor.UserID})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return NotificationDTO{}, ErrNotFound
		}
		return NotificationDTO{}, err
	}
	return NotificationDTO{
		ID: n.ID, Kind: n.Kind, Title: n.Title, Body: n.Body, Period: n.Period,
		RefType: n.RefType, RefID: n.RefID, IsRead: n.IsRead, CreatedAt: n.CreatedAt,
	}, nil
}

func (s *Service) UnreadCount(ctx context.Context, actor auth.Principal) (int32, error) {
	_ = s.EnsureReminders(ctx, actor)
	q, err := s.q(s.db)
	if err != nil {
		return 0, err
	}
	return q.CountUnreadNotifications(ctx, actor.UserID)
}

func toDetail(row GetChecklistByIDRow, items []PmsChecklistItem) ChecklistDetail {
	d := ChecklistDetail{
		ID: row.ID, VesselID: row.VesselID, VesselName: row.VesselName,
		Period: row.Period, Department: row.Department, Status: row.Status, CreatedAt: row.CreatedAt,
	}
	if row.SubmittedAt.Valid {
		t := row.SubmittedAt.Time
		d.SubmittedAt = &t
	}
	if row.Department == DeptEngine {
		rh := &RunningHoursDTO{
			RhMeP: strPtr(row.RhMeP),
			RhMeS: strPtr(row.RhMeS),
			RhAe1: strPtr(row.RhAe1),
			RhAe2: strPtr(row.RhAe2),
			RhAe3: strPtr(row.RhAe3),
		}
		if row.RhSyncedFrom.Valid {
			s := row.RhSyncedFrom.Time.In(wib()).Format("2006-01-02")
			rh.SyncedFrom = &s
		}
		d.RunningHours = rh
	}
	for _, it := range items {
		item := ChecklistItem{
			ID: it.ID, Code: it.TemplateCode, Title: it.Title,
			Status: it.Status, Notes: it.Notes, Order: it.SortOrder,
		}
		if it.DoneOn.Valid {
			s := it.DoneOn.Time.In(wib()).Format("2006-01-02")
			item.DoneOn = &s
		}
		d.Items = append(d.Items, item)
	}
	return d
}

func strPtr(v sql.NullString) *string {
	if !v.Valid {
		return nil
	}
	s := v.String
	return &s
}

func normalizePeriod(period string) (string, error) {
	period = strings.TrimSpace(period)
	if period == "" {
		now := time.Now().In(wib())
		return now.Format("2006-01"), nil
	}
	if _, err := time.ParseInLocation("2006-01", period, wib()); err != nil {
		return "", fmt.Errorf("%w: periode harus YYYY-MM", ErrValidation)
	}
	return period, nil
}

// periodDateRange returns [first day of month, first day of next month) as date values.
func periodDateRange(period string) (from, to time.Time, err error) {
	start, err := time.ParseInLocation("2006-01", period, wib())
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("%w: periode harus YYYY-MM", ErrValidation)
	}
	return start, start.AddDate(0, 1, 0), nil
}

func normalizeYear(year string) (int, error) {
	year = strings.TrimSpace(year)
	if year == "" {
		return time.Now().In(wib()).Year(), nil
	}
	y, err := strconv.Atoi(year)
	if err != nil || y < 2000 || y > 2100 {
		return 0, fmt.Errorf("%w: tahun harus YYYY (2000–2100)", ErrValidation)
	}
	return y, nil
}

func CurrentPeriod() string {
	return time.Now().In(wib()).Format("2006-01")
}

func CurrentYear() int {
	return time.Now().In(wib()).Year()
}

func wib() *time.Location {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.FixedZone("WIB", 7*3600)
	}
	return loc
}

func contains(ids []string, id string) bool {
	for _, x := range ids {
		if x == id {
			return true
		}
	}
	return false
}

func oneOf(v string, opts ...string) bool {
	for _, o := range opts {
		if v == o {
			return true
		}
	}
	return false
}

func mustJSON(v any) json.RawMessage {
	b, _ := json.Marshal(v)
	return b
}
