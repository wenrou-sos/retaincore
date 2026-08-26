package service

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"retaincore/internal/domain"
)

type countingPurger struct {
	calls atomic.Int32
}

func (p *countingPurger) Purge(_ context.Context, _ string, _ domain.PurgeMethod, _ time.Duration) (string, error) {
	p.calls.Add(1)
	return "evidence", nil
}

func TestCancelledWorkflowContextStopsWork(t *testing.T) {
	t.Run("evaluation", func(t *testing.T) {
		svc, fixed := newTestServices(t, LocalPurger{})
		seedDatasetAndPolicy(t, context.Background(), svc)
		fixed.Instant = fixed.Instant.Add(100 * 24 * time.Hour)

		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		created, err := svc.Evaluator.RunOnce(ctx)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("cancelled evaluation error = %v, want context.Canceled", err)
		}
		if created != 0 {
			t.Fatalf("cancelled evaluation created %d jobs, want 0", created)
		}
		jobs, listErr := svc.Queries.ListPurgeJobs(context.Background(), "", "", 10, 0)
		if listErr != nil {
			t.Fatalf("list purge jobs: %v", listErr)
		}
		if len(jobs) != 0 {
			t.Fatalf("cancelled evaluation persisted %d jobs, want 0", len(jobs))
		}
	})

	t.Run("execution", func(t *testing.T) {
		purger := &countingPurger{}
		svc, fixed := newTestServices(t, purger)
		seedDatasetAndPolicy(t, context.Background(), svc)
		fixed.Instant = fixed.Instant.Add(100 * 24 * time.Hour)
		if created, err := svc.Evaluator.RunOnce(context.Background()); err != nil || created != 1 {
			t.Fatalf("seed scheduled job: created=%d err=%v", created, err)
		}

		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		err := svc.Executor.processOnce(ctx)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("cancelled execution error = %v, want context.Canceled", err)
		}
		if calls := purger.calls.Load(); calls != 0 {
			t.Fatalf("cancelled execution called purger %d times, want 0", calls)
		}
		jobs, listErr := svc.Queries.ListPurgeJobs(context.Background(), "", "", 10, 0)
		if listErr != nil {
			t.Fatalf("list purge jobs: %v", listErr)
		}
		if len(jobs) != 1 || jobs[0].State != domain.PurgeJobScheduled {
			t.Fatalf("cancelled execution changed scheduled job: %#v", jobs)
		}
	})
}
