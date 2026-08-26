package service_test

import (
	"context"
	"testing"
	"time"

	"retaincore/internal/clock"
	"retaincore/internal/domain"
	"retaincore/internal/service"
	"retaincore/internal/store"
)

func TestApprovalRequiredPurgeJobsStayBlockedUntilApproved(t *testing.T) {
	now := time.Date(2026, 8, 26, 9, 0, 0, 0, time.UTC)

	t.Run("evaluation creates an awaiting approval job", func(t *testing.T) {
		repo, services := newApprovalHarness(t, "bug9-evaluation", now)
		seedApprovalDataset(t, repo, now)

		created, err := services.Evaluator.RunOnce(context.Background())
		if err != nil {
			t.Fatalf("run evaluation: %v", err)
		}
		if created != 1 {
			t.Fatalf("created jobs = %d, want 1", created)
		}
		jobs, err := repo.ListPurgeJobs(context.Background(), store.PurgeJobFilter{Limit: 10})
		if err != nil {
			t.Fatalf("list purge jobs: %v", err)
		}
		if len(jobs) != 1 || jobs[0].State != domain.PurgeJobAwaitingApproval {
			t.Fatalf("approval-required job state = %v, want awaiting_approval", jobs)
		}
	})

	t.Run("repository claim honors the approval gate", func(t *testing.T) {
		repo, services := newApprovalHarness(t, "bug9-claim", now)
		seedApprovalDataset(t, repo, now)
		job, err := domain.NewPurgeJob("job-approval", "dataset-approval", "policy-approval", 1, 3, "approval-key", now)
		if err != nil {
			t.Fatalf("new purge job: %v", err)
		}
		job.ScheduledAt = &now
		if err := job.TransitionTo(domain.PurgeJobScheduled, now); err != nil {
			t.Fatalf("schedule purge job: %v", err)
		}
		if err := job.TransitionTo(domain.PurgeJobAwaitingApproval, now); err != nil {
			t.Fatalf("mark awaiting approval: %v", err)
		}
		if err := repo.CreatePurgeJob(context.Background(), *job); err != nil {
			t.Fatalf("create purge job: %v", err)
		}

		claimed, err := repo.ClaimPurgeJobs(context.Background(), now, 10)
		if err != nil {
			t.Fatalf("claim before approval: %v", err)
		}
		if len(claimed) != 0 {
			t.Fatalf("claimed %d job(s) before approval, want 0", len(claimed))
		}
		if err := services.PurgeJobs.Approve(context.Background(), job.ID); err != nil {
			t.Fatalf("approve purge job: %v", err)
		}
		claimed, err = repo.ClaimPurgeJobs(context.Background(), now, 10)
		if err != nil {
			t.Fatalf("claim after approval: %v", err)
		}
		if len(claimed) != 1 || claimed[0].ID != job.ID {
			t.Fatalf("claimed after approval = %v, want job %q", claimed, job.ID)
		}
	})
}

func newApprovalHarness(t *testing.T, databaseName string, now time.Time) (*store.Store, *service.Services) {
	t.Helper()
	repo, err := store.Open(context.Background(), "file:"+databaseName+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = repo.Close() })
	services := service.New(service.Dependencies{
		Repository:       repo,
		Transactor:       repo,
		Clock:            clock.FixedClock{Instant: now},
		Purger:           service.LocalPurger{},
		MaxAttempts:      3,
		PurgeTimeout:     time.Second,
		Workers:          1,
		EvaluateInterval: time.Hour,
		ExecuteInterval:  time.Hour,
	})
	return repo, services
}

func seedApprovalDataset(t *testing.T, repo *store.Store, now time.Time) {
	t.Helper()
	ctx := context.Background()
	dataset, err := domain.NewDataset("dataset-approval", "待审批数据集", "customer", domain.ClassificationRestricted, "owner", now.Add(-60*24*time.Hour))
	if err != nil {
		t.Fatalf("new dataset: %v", err)
	}
	if err := repo.CreateDataset(ctx, *dataset); err != nil {
		t.Fatalf("create dataset: %v", err)
	}
	policy, err := domain.NewRetentionPolicy("policy-approval", "审批策略", "", 30*24*time.Hour, domain.PurgeMethodDelete, true, 0, now.Add(-60*24*time.Hour))
	if err != nil {
		t.Fatalf("new policy: %v", err)
	}
	policy.Status = domain.PolicyStatusActive
	if err := repo.CreatePolicy(ctx, *policy); err != nil {
		t.Fatalf("create policy: %v", err)
	}
	binding, err := domain.NewPolicyBinding(dataset.ID, policy.ID, policy.Version, now.Add(-59*24*time.Hour))
	if err != nil {
		t.Fatalf("new binding: %v", err)
	}
	if err := repo.CreateBinding(ctx, *binding); err != nil {
		t.Fatalf("create binding: %v", err)
	}
}
