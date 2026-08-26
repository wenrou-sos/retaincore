package store_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"retaincore/internal/domain"
	"retaincore/internal/store"
)

func TestClaimPurgeJobsRespectsExecutionWindow(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 8, 26, 10, 0, 0, 0, time.UTC)
	repo, err := store.Open(ctx, filepath.Join(t.TempDir(), "schedule.db"))
	if err != nil {
		t.Fatalf("打开存储失败: %v", err)
	}
	t.Cleanup(func() { _ = repo.Close() })

	dataset, err := domain.NewDataset("schedule-data", "调度数据", "logs", domain.ClassificationInternal, "governance", now)
	if err != nil {
		t.Fatalf("创建数据集失败: %v", err)
	}
	if err := repo.CreateDataset(ctx, *dataset); err != nil {
		t.Fatalf("保存数据集失败: %v", err)
	}
	approvedDataset, err := domain.NewDataset("approved-data", "审批数据", "logs", domain.ClassificationInternal, "governance", now)
	if err != nil {
		t.Fatalf("创建审批数据集失败: %v", err)
	}
	if err := repo.CreateDataset(ctx, *approvedDataset); err != nil {
		t.Fatalf("保存审批数据集失败: %v", err)
	}
	dueDataset, err := domain.NewDataset("due-data", "到点数据", "logs", domain.ClassificationInternal, "governance", now)
	if err != nil {
		t.Fatalf("创建到点数据集失败: %v", err)
	}
	if err := repo.CreateDataset(ctx, *dueDataset); err != nil {
		t.Fatalf("保存到点数据集失败: %v", err)
	}
	policy, err := domain.NewRetentionPolicy("schedule-policy", "调度策略", "", time.Hour, domain.PurgeMethodDelete, false, 0, now)
	if err != nil {
		t.Fatalf("创建策略失败: %v", err)
	}
	if err := repo.CreatePolicy(ctx, *policy); err != nil {
		t.Fatalf("保存策略失败: %v", err)
	}

	future := now.Add(time.Hour)
	futureJob, err := domain.NewPurgeJob("future-job", dataset.ID, policy.ID, 1, 3, "future-key", now)
	if err != nil {
		t.Fatalf("创建未来任务失败: %v", err)
	}
	futureJob.State = domain.PurgeJobScheduled
	futureJob.ScheduledAt = &future
	if err := repo.CreatePurgeJob(ctx, *futureJob); err != nil {
		t.Fatalf("保存未来任务失败: %v", err)
	}

	approvedJob, err := domain.NewPurgeJob("approved-job", approvedDataset.ID, policy.ID, 1, 3, "approved-key", now)
	if err != nil {
		t.Fatalf("创建审批任务失败: %v", err)
	}
	approvedJob.State = domain.PurgeJobApproved
	if err := repo.CreatePurgeJob(ctx, *approvedJob); err != nil {
		t.Fatalf("保存审批任务失败: %v", err)
	}
	dueJob, err := domain.NewPurgeJob("due-job", dueDataset.ID, policy.ID, 1, 3, "due-key", now)
	if err != nil {
		t.Fatalf("创建到点任务失败: %v", err)
	}
	dueJob.State = domain.PurgeJobScheduled
	dueJob.ScheduledAt = &now
	if err := repo.CreatePurgeJob(ctx, *dueJob); err != nil {
		t.Fatalf("保存到点任务失败: %v", err)
	}

	claimed, err := repo.ClaimPurgeJobs(ctx, now, 10)
	if err != nil {
		t.Fatalf("抢占任务失败: %v", err)
	}
	if len(claimed) != 2 || claimed[0].ID != approvedJob.ID || claimed[1].ID != dueJob.ID {
		t.Fatalf("当前时刻只能抢占已批准和已到点任务，实际 %#v", claimed)
	}
	if claimed[1].State != domain.PurgeJobRunning || claimed[1].ScheduledAt == nil || !claimed[1].ScheduledAt.Equal(now) {
		t.Fatalf("到点任务应进入运行态并保留调度时间，实际 %#v", claimed[1])
	}
	storedFuture, err := repo.GetPurgeJob(ctx, futureJob.ID)
	if err != nil {
		t.Fatalf("读取未来任务失败: %v", err)
	}
	if storedFuture.State != domain.PurgeJobScheduled || storedFuture.ScheduledAt == nil || !storedFuture.ScheduledAt.Equal(future) {
		t.Fatalf("未来任务不应被改变，实际状态=%s scheduled_at=%v", storedFuture.State, storedFuture.ScheduledAt)
	}
}
