package service

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"retaincore/internal/clock"
	"retaincore/internal/domain"
	"retaincore/internal/store"
)

type failingPurger struct{}

func (failingPurger) Purge(_ context.Context, _ string, _ domain.PurgeMethod, _ time.Duration) (string, error) {
	return "", errors.New("清除失败")
}

func newTestServices(t *testing.T, purger Purger) (*Services, *clock.FixedClock) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	repo, err := store.Open(context.Background(), path)
	if err != nil {
		t.Fatalf("打开存储失败: %v", err)
	}
	t.Cleanup(func() { _ = repo.Close() })
	fixed := &clock.FixedClock{Instant: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	svc := New(Dependencies{
		Repository:       repo,
		Transactor:       repo,
		Clock:            fixed,
		Purger:           purger,
		MaxAttempts:      3,
		PurgeTimeout:     time.Second,
		Workers:          2,
		EvaluateInterval: time.Second,
		ExecuteInterval:  time.Second,
	})
	return svc, fixed
}

func seedDatasetAndPolicy(t *testing.T, ctx context.Context, svc *Services) {
	t.Helper()
	if _, err := svc.Datasets.Create(ctx, "cust-1", "订单", "customer", domain.ClassificationInternal, "owner"); err != nil {
		t.Fatalf("创建数据集失败: %v", err)
	}
	if _, err := svc.Policies.Create(ctx, "p-30d", "30 天", "", 30*24*time.Hour, domain.PurgeMethodDelete, false, 0); err != nil {
		t.Fatalf("创建策略失败: %v", err)
	}
	if err := svc.Policies.Activate(ctx, "p-30d"); err != nil {
		t.Fatalf("激活策略失败: %v", err)
	}
	if _, err := svc.Datasets.Bind(ctx, "cust-1", "p-30d"); err != nil {
		t.Fatalf("绑定失败: %v", err)
	}
}

func TestEvaluationCreatesIdempotentJobs(t *testing.T) {
	svc, fixed := newTestServices(t, LocalPurger{})
	ctx := context.Background()
	seedDatasetAndPolicy(t, ctx, svc)

	fixed.Instant = fixed.Instant.Add(100 * 24 * time.Hour)
	created, err := svc.Evaluator.RunOnce(ctx)
	if err != nil {
		t.Fatalf("评估失败: %v", err)
	}
	if created != 1 {
		t.Fatalf("应调度 1 个任务，实际 %d", created)
	}
	created, err = svc.Evaluator.RunOnce(ctx)
	if err != nil {
		t.Fatalf("二次评估失败: %v", err)
	}
	if created != 0 {
		t.Fatalf("二次评估不应重复调度，实际 %d", created)
	}
}

func TestExecutorCompletesAndPurges(t *testing.T) {
	svc, fixed := newTestServices(t, LocalPurger{})
	ctx := context.Background()
	seedDatasetAndPolicy(t, ctx, svc)

	fixed.Instant = fixed.Instant.Add(100 * 24 * time.Hour)
	if _, err := svc.Evaluator.RunOnce(ctx); err != nil {
		t.Fatalf("评估失败: %v", err)
	}
	if err := svc.Executor.processOnce(ctx); err != nil {
		t.Fatalf("执行失败: %v", err)
	}
	got, err := svc.Datasets.Get(ctx, "cust-1")
	if err != nil {
		t.Fatalf("读取数据集失败: %v", err)
	}
	if got.Status != domain.DatasetStatusPurged {
		t.Fatalf("数据集应已清除，实际 %s", got.Status)
	}
}

func TestExecutorRetriesOnFailure(t *testing.T) {
	svc, fixed := newTestServices(t, failingPurger{})
	ctx := context.Background()
	seedDatasetAndPolicy(t, ctx, svc)

	fixed.Instant = fixed.Instant.Add(100 * 24 * time.Hour)
	if _, err := svc.Evaluator.RunOnce(ctx); err != nil {
		t.Fatalf("评估失败: %v", err)
	}
	if err := svc.Executor.processOnce(ctx); err != nil {
		t.Fatalf("执行失败: %v", err)
	}
	jobs, err := svc.Queries.ListPurgeJobs(ctx, "", domain.PurgeJobState(""), 10, 0)
	if err != nil {
		t.Fatalf("查询任务失败: %v", err)
	}
	if len(jobs) != 1 {
		t.Fatalf("应有 1 个任务，实际 %d", len(jobs))
	}
	if jobs[0].State != domain.PurgeJobScheduled || jobs[0].AttemptCount != 1 {
		t.Fatalf("失败后应回到 scheduled 且尝试次数为 1，实际 %s/%d", jobs[0].State, jobs[0].AttemptCount)
	}
}

func TestHoldBlocksEvaluation(t *testing.T) {
	svc, fixed := newTestServices(t, LocalPurger{})
	ctx := context.Background()
	seedDatasetAndPolicy(t, ctx, svc)

	if _, err := svc.Holds.Create(ctx, "诉讼", "调查中", []string{"cust-1"}, nil); err != nil {
		t.Fatalf("创建冻结失败: %v", err)
	}
	fixed.Instant = fixed.Instant.Add(100 * 24 * time.Hour)
	created, err := svc.Evaluator.RunOnce(ctx)
	if err != nil {
		t.Fatalf("评估失败: %v", err)
	}
	if created != 0 {
		t.Fatalf("冻结期间不应调度任务，实际 %d", created)
	}
}
