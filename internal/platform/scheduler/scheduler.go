// Package scheduler runs recurring jobs inside the worker process.
//
// Jobs must be idempotent. The scheduler itself does not deduplicate work;
// idempotency is enforced by unique database constraints (added with the PMS slice).
package scheduler

import (
	"context"
	"log/slog"
	"sync"
	"time"
)

// Clock provides the current time so tests can inject a fake clock.
type Clock interface {
	Now() time.Time
}

// Job is one named unit of work with a schedule.
type Job struct {
	Name     string
	Schedule Schedule
	Run      func(ctx context.Context) error
}

// RealClock uses the system wall clock.
type RealClock struct{}

// Now returns time.Now().
func (RealClock) Now() time.Time { return time.Now() }

// Scheduler runs jobs until the context is cancelled.
type Scheduler struct {
	log   *slog.Logger
	clock Clock
	jobs  []Job
	// waitUntil blocks until clock reaches until or ctx is done.
	// Overridden in tests for deterministic timing.
	waitUntil func(ctx context.Context, until time.Time) error
}

// New builds a scheduler. clock may be nil (defaults to RealClock).
func New(log *slog.Logger, clock Clock, jobs []Job) *Scheduler {
	if clock == nil {
		clock = RealClock{}
	}
	s := &Scheduler{
		log:   log,
		clock: clock,
		jobs:  append([]Job(nil), jobs...),
	}
	s.waitUntil = s.systemWaitUntil
	return s
}

// Run blocks until ctx is cancelled. With an empty job list it just waits on ctx.
func (s *Scheduler) Run(ctx context.Context) {
	if len(s.jobs) == 0 {
		<-ctx.Done()
		return
	}

	var wg sync.WaitGroup
	for _, job := range s.jobs {
		wg.Add(1)
		go func(job Job) {
			defer wg.Done()
			s.runJob(ctx, job)
		}(job)
	}
	wg.Wait()
}

func (s *Scheduler) runJob(ctx context.Context, job Job) {
	for {
		if ctx.Err() != nil {
			return
		}
		next := job.Schedule.Next(s.clock.Now())
		if err := s.waitUntil(ctx, next); err != nil {
			return
		}
		s.execute(ctx, job)
	}
}

func (s *Scheduler) execute(ctx context.Context, job Job) {
	if s.log != nil {
		s.log.Info("scheduler job start", "job", job.Name)
	}
	err := job.Run(ctx)
	if err != nil {
		if s.log != nil {
			s.log.Error("scheduler job failed", "job", job.Name, "err", err)
		}
		return
	}
	if s.log != nil {
		s.log.Info("scheduler job ok", "job", job.Name)
	}
}

func (s *Scheduler) systemWaitUntil(ctx context.Context, until time.Time) error {
	for {
		delay := until.Sub(s.clock.Now())
		if delay <= 0 {
			return nil
		}
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
			if !s.clock.Now().Before(until) {
				return nil
			}
			// Injected clocks may not advance with wall time; retry.
		}
	}
}
