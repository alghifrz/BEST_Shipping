package scheduler

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func wib() *time.Location {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		panic(err)
	}
	return loc
}

func TestMonthlyAtBeforeExactAfter(t *testing.T) {
	loc := wib()
	sched := MonthlyAt(1, 8, 0, loc)

	before := time.Date(2026, 3, 1, 7, 59, 59, 0, loc)
	exact := time.Date(2026, 3, 1, 8, 0, 0, 0, loc)
	after := time.Date(2026, 3, 1, 8, 0, 1, 0, loc)

	wantMarch := time.Date(2026, 3, 1, 8, 0, 0, 0, loc)
	wantApril := time.Date(2026, 4, 1, 8, 0, 0, 0, loc)

	if got := sched.Next(before); !got.Equal(wantMarch) {
		t.Fatalf("before: got %v, want %v", got, wantMarch)
	}
	if got := sched.Next(exact); !got.Equal(wantApril) {
		t.Fatalf("exact: got %v, want %v (strictly after)", got, wantApril)
	}
	if got := sched.Next(after); !got.Equal(wantApril) {
		t.Fatalf("after: got %v, want %v", got, wantApril)
	}
}

func TestMonthlyAtYearRollover(t *testing.T) {
	loc := wib()
	sched := MonthlyAt(1, 8, 0, loc)

	afterDec := time.Date(2026, 12, 1, 8, 0, 0, 0, loc)
	want := time.Date(2027, 1, 1, 8, 0, 0, 0, loc)
	if got := sched.Next(afterDec); !got.Equal(want) {
		t.Fatalf("year rollover: got %v, want %v", got, want)
	}
}

func TestMonthlyAtClampsShortMonth(t *testing.T) {
	loc := wib()
	sched := MonthlyAt(31, 8, 0, loc)

	// After 31 Jan → next is Feb clamped to 28 (non-leap 2025).
	afterJan := time.Date(2025, 1, 31, 8, 0, 0, 0, loc)
	wantFeb := time.Date(2025, 2, 28, 8, 0, 0, 0, loc)
	if got := sched.Next(afterJan); !got.Equal(wantFeb) {
		t.Fatalf("feb clamp: got %v, want %v", got, wantFeb)
	}

	// After 28 Feb → March 31.
	afterFeb := time.Date(2025, 2, 28, 8, 0, 0, 0, loc)
	wantMar := time.Date(2025, 3, 31, 8, 0, 0, 0, loc)
	if got := sched.Next(afterFeb); !got.Equal(wantMar) {
		t.Fatalf("mar: got %v, want %v", got, wantMar)
	}

	// April has 30 days.
	afterMar := time.Date(2025, 3, 31, 8, 0, 0, 0, loc)
	wantApr := time.Date(2025, 4, 30, 8, 0, 0, 0, loc)
	if got := sched.Next(afterMar); !got.Equal(wantApr) {
		t.Fatalf("apr clamp: got %v, want %v", got, wantApr)
	}
}

type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) Set(t time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = t
}

func TestSchedulerRunsJobOncePerSchedule(t *testing.T) {
	loc := wib()
	clock := &fakeClock{now: time.Date(2026, 3, 1, 7, 0, 0, 0, loc)}
	var runs atomic.Int32
	var waits atomic.Int32
	firstDone := make(chan struct{})

	job := Job{
		Name:     "once",
		Schedule: MonthlyAt(1, 8, 0, loc),
		Run: func(context.Context) error {
			if runs.Add(1) == 1 {
				close(firstDone)
			}
			return nil
		},
	}

	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	s := New(log, clock, []Job{job})
	s.waitUntil = func(ctx context.Context, until time.Time) error {
		n := waits.Add(1)
		clock.Set(until)
		if n == 1 {
			return nil // fire once at March 1 08:00
		}
		// Second wait would be April 1; block until cancel so we assert a single run.
		<-ctx.Done()
		return ctx.Err()
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		s.Run(ctx)
		close(done)
	}()

	select {
	case <-firstDone:
	case <-time.After(2 * time.Second):
		cancel()
		t.Fatal("timed out waiting for job run")
	}

	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("scheduler did not stop")
	}

	if got := runs.Load(); got != 1 {
		t.Fatalf("runs = %d, want 1", got)
	}
}

func TestSchedulerJobErrorDoesNotStopOthers(t *testing.T) {
	loc := wib()
	clock := &fakeClock{now: time.Date(2026, 3, 1, 7, 0, 0, 0, loc)}

	var aRuns, bRuns atomic.Int32
	aStarted := make(chan struct{})
	bDone := make(chan struct{})

	jobs := []Job{
		{
			Name:     "failing",
			Schedule: MonthlyAt(1, 8, 0, loc),
			Run: func(context.Context) error {
				aRuns.Add(1)
				close(aStarted)
				return errors.New("boom")
			},
		},
		{
			Name:     "ok",
			Schedule: MonthlyAt(1, 8, 0, loc),
			Run: func(context.Context) error {
				<-aStarted // ensure failing job got a chance
				bRuns.Add(1)
				close(bDone)
				return nil
			},
		},
	}

	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	s := New(log, clock, jobs)

	var waitCount atomic.Int32
	s.waitUntil = func(ctx context.Context, until time.Time) error {
		n := waitCount.Add(1)
		clock.Set(until)
		// After each job has fired once, block until cancel so they don't loop forever.
		if n > 2 {
			<-ctx.Done()
			return ctx.Err()
		}
		return nil
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		s.Run(ctx)
		close(done)
	}()

	select {
	case <-bDone:
	case <-time.After(2 * time.Second):
		cancel()
		t.Fatal("timed out waiting for successful job")
	}

	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("scheduler did not stop")
	}

	if aRuns.Load() < 1 {
		t.Fatal("failing job never ran")
	}
	if bRuns.Load() < 1 {
		t.Fatal("successful job never ran")
	}
}

func TestSchedulerEmptyJobsWaitsForCancel(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	s := New(log, RealClock{}, nil)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		s.Run(ctx)
		close(done)
	}()

	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("empty scheduler did not return on cancel")
	}
}
