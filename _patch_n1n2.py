from pathlib import Path

ROOT = Path(r"D:\Project\DIUK\BEST Shipping\best-fleet-monitoring")

# --- pms/service.go: constants ---
pms = ROOT / "internal" / "pms" / "service.go"
text = pms.read_text(encoding="utf-8")
old = '\tNotifyKindPMS      = "pms_monthly"\n\tNotifyKindReminder = "pms_reminder"\n)'
new = (
    '\tNotifyKindPMS          = "pms_monthly"\n'
    '\tNotifyKindReminder     = "pms_reminder"\n'
    '\tNotifyKindDailyMissing = "daily_missing"\n)'
)
if old not in text:
    raise SystemExit("pms const block not found")
text = text.replace(old, new, 1)

old_ensure = '''// EnsureReminders upserts in-app reminders for unfinished PMS checklists in the current period.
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
	return nil
}'''

new_ensure = '''// EnsureReminders upserts in-app reminders for unfinished PMS checklists and missing daily reports.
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
}'''

if old_ensure not in text:
    raise SystemExit("EnsureReminders block not found")
text = text.replace(old_ensure, new_ensure, 1)
pms.write_text(text, encoding="utf-8")
print("patched pms/service.go")

# --- main.go ---
main = ROOT / "cmd" / "server" / "main.go"
mtext = main.read_text(encoding="utf-8")
old_main = '''\tdailySvc.SetAfterSubmit(func(ctx context.Context, vesselID, reportDate string) error {
\t\treturn pmsSvc.SyncRunningHours(ctx, vesselID, reportDate)
\t})'''
new_main = '''\tdailySvc.SetAfterSubmit(func(ctx context.Context, vesselID, reportDate string) error {
\t\t_ = pmsSvc.DismissDailyMissing(ctx, vesselID, reportDate)
\t\treturn pmsSvc.SyncRunningHours(ctx, vesselID, reportDate)
\t})'''
if old_main not in mtext:
    raise SystemExit("main afterSubmit not found")
main.write_text(mtext.replace(old_main, new_main, 1), encoding="utf-8")
print("patched main.go")
