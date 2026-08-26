package service

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"retaincore/internal/domain"
	"retaincore/internal/store"
)

// PurgeExecutor 消费可执行的清除任务，调用清除适配器并处理重试。
type PurgeExecutor struct {
	*base
}

// Run 启动执行循环，直到上下文取消。
func (e *PurgeExecutor) Run(ctx context.Context) {
	ticker := time.NewTicker(e.executeEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			slog.Info("清除执行器已停止")
			return
		case <-ticker.C:
			if err := e.processOnce(ctx); err != nil {
				slog.Error("清除执行失败", "error", err)
			}
		}
	}
}

func (e *PurgeExecutor) processOnce(ctx context.Context) error {
	claimAt := e.clock.Now()
	if e.executeEvery > 0 {
		claimAt = claimAt.Add(-e.executeEvery)
	}
	jobs, err := e.repo.ClaimPurgeJobs(ctx, claimAt, e.workers)
	if err != nil {
		return err
	}
	var wg sync.WaitGroup
	for _, job := range jobs {
		wg.Add(1)
		go func(job domain.PurgeJob) {
			defer wg.Done()
			e.executeJob(ctx, job)
		}(job)
	}
	wg.Wait()
	return nil
}

func (e *PurgeExecutor) executeJob(ctx context.Context, job domain.PurgeJob) {
	policy, err := e.repo.GetPolicy(ctx, job.PolicyID)
	if err != nil {
		e.failJob(ctx, job, err)
		return
	}
	evidence, err := e.purger.Purge(ctx, job.DatasetID, policy.PurgeMethod, e.purgeTimeout)
	if err != nil {
		e.failJob(ctx, job, err)
		return
	}
	if err := e.completeJob(ctx, job, evidence); err != nil {
		slog.Error("完成任务失败", "job_id", job.ID, "error", err)
	}
}

func (e *PurgeExecutor) failJob(ctx context.Context, job domain.PurgeJob, cause error) {
	now := e.clock.Now()
	retry, err := e.repo.FailPurgeJob(ctx, job.ID, cause.Error(), now)
	if err != nil {
		slog.Error("标记任务失败出错", "job_id", job.ID, "error", err)
		return
	}
	details := map[string]any{"error": cause.Error(), "retry": retry}
	_ = e.record(ctx, "purge_job", job.ID, domain.AuditActionPurgeJobFailed, details)
}

func (e *PurgeExecutor) completeJob(ctx context.Context, job domain.PurgeJob, evidence string) error {
	now := e.clock.Now()
	return e.tx.WithinTx(ctx, func(repo store.Repository) error {
		if err := repo.CompletePurgeJob(ctx, job.ID, evidence, now); err != nil {
			return err
		}
		dataset, err := repo.GetDataset(ctx, job.DatasetID)
		if err != nil {
			return err
		}
		if err := dataset.MarkPurged(); err != nil {
			return err
		}
		if err := repo.SetDatasetStatus(ctx, job.DatasetID, dataset.Status, now); err != nil {
			return err
		}
		if err := repo.AppendAudit(ctx, domain.NewAuditRecord(newID(), now, Actor(ctx), domain.AuditActionPurgeJobCompleted, "purge_job", job.ID, map[string]any{"evidence": evidence})); err != nil {
			return err
		}
		return repo.AppendAudit(ctx, domain.NewAuditRecord(newID(), now, Actor(ctx), domain.AuditActionDatasetPurged, "dataset", job.DatasetID, nil))
	})
}
