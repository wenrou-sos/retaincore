package service

import (
	"context"
	"testing"
	"time"

	"retaincore/internal/domain"
)

func TestFailedFinalPurgeAttemptPreservesFailureState(t *testing.T) {
	svc, fixed := newTestServices(t, failingPurger{})
	ctx := context.Background()
	seedDatasetAndPolicy(t, ctx, svc)

	fixed.Instant = fixed.Instant.Add(100 * 24 * time.Hour)
	if _, err := svc.Evaluator.RunOnce(ctx); err != nil {
		t.Fatalf("评估失败: %v", err)
	}
	for attempt := 1; attempt <= 3; attempt++ {
		if err := svc.Executor.processOnce(ctx); err != nil {
			t.Fatalf("第 %d 次执行失败: %v", attempt, err)
		}
	}

	jobs, err := svc.Queries.ListPurgeJobs(ctx, "cust-1", "", 10, 0)
	if err != nil {
		t.Fatalf("查询任务失败: %v", err)
	}
	if len(jobs) != 1 {
		t.Fatalf("应有 1 个任务，实际 %d", len(jobs))
	}
	job := jobs[0]
	if job.State != domain.PurgeJobFailed || job.AttemptCount != job.MaxAttempts {
		t.Fatalf("最终失败应停留在 failed 且耗尽尝试次数，实际 %s/%d/%d", job.State, job.AttemptCount, job.MaxAttempts)
	}
	if job.EvidenceDigest != "" || job.CompletedAt != nil {
		t.Fatalf("失败任务不得带完成证据或完成时间: evidence=%q completed_at=%v", job.EvidenceDigest, job.CompletedAt)
	}

	dataset, err := svc.Datasets.Get(ctx, "cust-1")
	if err != nil {
		t.Fatalf("读取数据集失败: %v", err)
	}
	if dataset.Status != domain.DatasetStatusActive {
		t.Fatalf("外部清除失败后数据集必须保持 active，实际 %s", dataset.Status)
	}

	records, err := svc.Queries.ListAudit(ctx, "", "", 100, 0)
	if err != nil {
		t.Fatalf("读取审计记录失败: %v", err)
	}
	for _, record := range records {
		if record.Action == domain.AuditActionPurgeJobCompleted || record.Action == domain.AuditActionDatasetPurged {
			t.Fatalf("外部清除失败不得产生完成审计，实际出现 %s", record.Action)
		}
	}
}
