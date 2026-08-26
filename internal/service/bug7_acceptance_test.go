package service

import (
	"context"
	"testing"
	"time"

	"retaincore/internal/domain"
)

func TestMultiDatasetHoldPersistsCoverageAndCancelsAllJobs(t *testing.T) {
	svc, fixed := newTestServices(t, LocalPurger{})
	ctx := context.Background()

	for _, id := range []string{"dataset-a", "dataset-b", "dataset-c"} {
		if _, err := svc.Datasets.Create(ctx, id, id, "customer", domain.ClassificationInternal, "owner"); err != nil {
			t.Fatalf("create dataset %s: %v", id, err)
		}
	}
	if _, err := svc.Policies.Create(ctx, "policy-30d", "30 days", "", 30*24*time.Hour, domain.PurgeMethodDelete, false, 0); err != nil {
		t.Fatalf("create policy: %v", err)
	}
	if err := svc.Policies.Activate(ctx, "policy-30d"); err != nil {
		t.Fatalf("activate policy: %v", err)
	}
	for _, id := range []string{"dataset-a", "dataset-b", "dataset-c"} {
		if _, err := svc.Datasets.Bind(ctx, id, "policy-30d"); err != nil {
			t.Fatalf("bind dataset %s: %v", id, err)
		}
	}

	fixed.Instant = fixed.Instant.Add(100 * 24 * time.Hour)
	created, err := svc.Evaluator.RunOnce(ctx)
	if err != nil {
		t.Fatalf("schedule purge jobs: %v", err)
	}
	if created != 3 {
		t.Fatalf("expected 3 scheduled jobs, got %d", created)
	}

	hold, err := svc.Holds.Create(ctx, "investigation", "preserve related records", []string{"dataset-a", "dataset-b", "dataset-c"}, nil)
	if err != nil {
		t.Fatalf("create multi-dataset hold: %v", err)
	}
	holds, err := svc.Holds.List(ctx)
	if err != nil {
		t.Fatalf("reload holds: %v", err)
	}
	if len(holds) != 1 || holds[0].ID != hold.ID {
		t.Fatalf("expected persisted hold %s, got %#v", hold.ID, holds)
	}
	for _, id := range []string{"dataset-a", "dataset-b", "dataset-c"} {
		if !holds[0].Covers(id) {
			t.Errorf("reloaded hold does not cover %s", id)
		}
	}

	jobs, err := svc.Queries.ListPurgeJobs(ctx, "", "", 10, 0)
	if err != nil {
		t.Fatalf("list purge jobs: %v", err)
	}
	states := make(map[string]domain.PurgeJobState, len(jobs))
	for _, job := range jobs {
		states[job.DatasetID] = job.State
	}
	for _, id := range []string{"dataset-a", "dataset-b", "dataset-c"} {
		if states[id] != domain.PurgeJobCancelled {
			t.Errorf("purge job for %s should be cancelled, got %s", id, states[id])
		}
	}
}
