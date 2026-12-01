package due_test

import (
	"testing"
	"time"

	"github.com/diuk-solution/best-fleet/internal/pms/due"
)

func wib() *time.Location {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.FixedZone("WIB", 7*3600)
	}
	return loc
}

func date(loc *time.Location, y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 12, 0, 0, 0, loc)
}

func f64Ptr(v float64) *float64 { return &v }

func TestDaily(t *testing.T) {
	loc := wib()
	today := date(loc, 2026, 3, 15)
	yesterday := date(loc, 2026, 3, 14)

	cases := []struct {
		name string
		last *time.Time
		want string
	}{
		{"no_exec", nil, due.StatusBelum},
		{"done_today", &today, due.StatusSelesai},
		{"done_yesterday", &yesterday, due.StatusBelum},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := due.Evaluate(due.Input{
				IntervalKind: due.KindDaily,
				Now:          today,
				Location:     loc,
				LastDoneOn:   tc.last,
			})
			if got != tc.want {
				t.Fatalf("got %s want %s", got, tc.want)
			}
		})
	}
}

func TestWeeklyRolling(t *testing.T) {
	loc := wib()
	monday := date(loc, 2026, 3, 16)
	sundayPrev := date(loc, 2026, 3, 15)
	tuesday := date(loc, 2026, 3, 17)
	nextMonday := date(loc, 2026, 3, 23)
	afterDue := date(loc, 2026, 3, 24)

	cases := []struct {
		name string
		now  time.Time
		last *time.Time
		want string
	}{
		{"before_due", tuesday, &monday, due.StatusSelesai},
		{"rolling_across_week_boundary", monday, &sundayPrev, due.StatusSelesai},
		{"on_due", nextMonday, &monday, due.StatusBelum},
		{"after_due", afterDue, &monday, due.StatusLewat},
		{"no_exec", monday, nil, due.StatusBelum},
		{"year_boundary", date(loc, 2026, 1, 2), ptrDate(loc, 2025, 12, 29), due.StatusSelesai},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := due.Evaluate(due.Input{
				IntervalKind: due.KindWeekly,
				Now:          tc.now,
				Location:     loc,
				LastDoneOn:   tc.last,
			})
			if got != tc.want {
				t.Fatalf("got %s want %s", got, tc.want)
			}
		})
	}
}

func TestWeeksRolling(t *testing.T) {
	loc := wib()
	last := date(loc, 2026, 3, 1)
	two := 2
	cases := []struct {
		name string
		now  time.Time
		want string
	}{
		{"before_due", date(loc, 2026, 3, 14), due.StatusSelesai},
		{"on_due", date(loc, 2026, 3, 15), due.StatusBelum},
		{"after_due", date(loc, 2026, 3, 16), due.StatusLewat},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := due.Evaluate(due.Input{
				IntervalKind: due.KindWeeks, IntervalValue: &two,
				Now: tc.now, Location: loc, LastDoneOn: &last,
			})
			if got != tc.want {
				t.Fatalf("got %s want %s", got, tc.want)
			}
		})
	}
}

func TestMonthlyMonthYearBoundary(t *testing.T) {
	loc := wib()
	cases := []struct {
		name string
		now  time.Time
		last *time.Time
		want string
	}{
		{"before_due", date(loc, 2026, 3, 20), ptrDate(loc, 2026, 3, 1), due.StatusSelesai},
		{"rolling_from_previous_month", date(loc, 2026, 3, 1), ptrDate(loc, 2026, 2, 28), due.StatusSelesai},
		{"on_due", date(loc, 2026, 3, 28), ptrDate(loc, 2026, 2, 28), due.StatusBelum},
		{"after_due", date(loc, 2026, 3, 29), ptrDate(loc, 2026, 2, 28), due.StatusLewat},
		{"year_boundary", date(loc, 2026, 1, 5), ptrDate(loc, 2025, 12, 31), due.StatusSelesai},
		{"no_exec", date(loc, 2026, 3, 1), nil, due.StatusBelum},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := due.Evaluate(due.Input{
				IntervalKind: due.KindMonthly,
				Now:          tc.now,
				Location:     loc,
				LastDoneOn:   tc.last,
			})
			if got != tc.want {
				t.Fatalf("got %s want %s", got, tc.want)
			}
		})
	}
}

func TestMonthsRolling(t *testing.T) {
	loc := wib()
	last := date(loc, 2026, 1, 10)
	n := 2

	cases := []struct {
		name string
		now  time.Time
		last *time.Time
		want string
	}{
		{"no_baseline", date(loc, 2026, 3, 1), nil, due.StatusBelumAdaBaseline},
		{"before_due", date(loc, 2026, 2, 1), &last, due.StatusSelesai}, // due 2026-03-10
		{"segera", date(loc, 2026, 3, 8), &last, due.StatusSegera},      // 2 days left of ~60
		{"on_due", date(loc, 2026, 3, 10), &last, due.StatusBelum},
		{"after_due", date(loc, 2026, 3, 11), &last, due.StatusLewat},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := due.Evaluate(due.Input{
				IntervalKind:  due.KindMonths,
				IntervalValue: &n,
				Now:           tc.now,
				Location:      loc,
				LastDoneOn:    tc.last,
			})
			if got != tc.want {
				t.Fatalf("got %s want %s", got, tc.want)
			}
		})
	}
}

func TestHours(t *testing.T) {
	h := 1000
	cases := []struct {
		name   string
		lastRH *float64
		currRH *float64
		want   string
	}{
		{"no_baseline", nil, f64Ptr(500), due.StatusBelumAdaBaseline},
		{"no_current_rh", f64Ptr(1000), nil, due.StatusRHBelumAda},
		{"before_due", f64Ptr(1000), f64Ptr(1500), due.StatusSelesai}, // next 2000; rem 500 > 10%
		{"segera", f64Ptr(1000), f64Ptr(1950), due.StatusSegera},      // rem 50 = 5%
		{"exact_due", f64Ptr(1000), f64Ptr(2000), due.StatusBelum},
		{"after_due", f64Ptr(1000), f64Ptr(2100), due.StatusLewat},
		{"rh_went_backwards", f64Ptr(1000), f64Ptr(900), due.StatusLewat}, // odd data, no panic
		{"same_as_baseline", f64Ptr(1000), f64Ptr(1000), due.StatusSelesai},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			iv := &h
			got := due.Evaluate(due.Input{
				IntervalKind:  due.KindHours,
				IntervalValue: iv,
				LastRHAtDone:  tc.lastRH,
				CurrentRH:     tc.currRH,
				Now:           time.Now(),
				Location:      wib(),
			})
			if got != tc.want {
				t.Fatalf("got %s want %s", got, tc.want)
			}
		})
	}

	t.Run("nil_interval", func(t *testing.T) {
		got := due.Evaluate(due.Input{
			IntervalKind: due.KindHours,
			LastRHAtDone: f64Ptr(1),
			CurrentRH:    f64Ptr(2),
			Location:     wib(),
		})
		if got != due.StatusBelum {
			t.Fatalf("got %s", got)
		}
	})
}

func TestSegeraThresholdConstant(t *testing.T) {
	if due.SegeraThresholdFraction != 0.10 {
		t.Fatalf("expected 0.10, got %v", due.SegeraThresholdFraction)
	}
}

func ptrDate(loc *time.Location, y int, m time.Month, d int) *time.Time {
	t := date(loc, y, m, d)
	return &t
}
