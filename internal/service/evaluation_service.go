package service

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"retaincore/internal/domain"
	"retaincore/internal/store"
)

// EvaluationService 周期性或手动评估数据集的保留资格并调度清除任务。
type EvaluationService struct {
	*base
}

// RunOnce 执行一轮资格评估，返回本轮新调度的清除任务数量。
func (s *EvaluationService) RunOnce(ctx context.Context) (int, error) {
	now := s.clock.Now()
	datasets, err := s.repo.ListDatasets(ctx, store.DatasetFilter{Limit: 10000})
	if err != nil {
		return 0, err
	}

	created := 0
	var firstErr error
	for _, dataset := range datasets {
		if createdOne, err := s.evaluateDataset(ctx, dataset, now); err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		} else if createdOne {
			created++
		}
	}

	if created > 0 {
		if err := s.record(ctx, "evaluation", "", domain.AuditActionEvaluationTriggered, map[string]any{"created": created}); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return created, firstErr
}

func (s *EvaluationService) evaluateDataset(ctx context.Context, dataset domain.Dataset, now time.Time) (bool, error) {
	policy, err := s.repo.CurrentPolicyForDataset(ctx, dataset.ID)
	if err != nil {
		var notFound *domain.NotFoundError
		if errors.As(err, &notFound) {
			return false, nil
		}
		return false, err
	}

	holds, err := s.repo.ActiveHoldsForDataset(ctx, dataset.ID, now)
	if err != nil {
		return false, err
	}
	exception, err := s.activeException(ctx, dataset.ID)
	if err != nil {
		return false, err
	}

	result := domain.EvaluateEligibility(dataset, policy, exception, now, len(holds) > 0)
	if !result.Eligible {
		return false, nil
	}

	open, err := s.repo.HasOpenPurgeJob(ctx, dataset.ID)
	if err != nil {
		return false, err
	}
	if open {
		return false, nil
	}

	if err := s.scheduleJob(ctx, dataset, policy, now); err != nil {
		var conflict *domain.ConflictError
		if errors.As(err, &conflict) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (s *EvaluationService) activeException(ctx context.Context, datasetID string) (*domain.Exception, error) {
	exception, err := s.repo.GetActiveException(ctx, datasetID)
	if err != nil {
		var notFound *domain.NotFoundError
		if errors.As(err, &notFound) {
			return nil, nil
		}
		return nil, err
	}
	return &exception, nil
}

func (s *EvaluationService) scheduleJob(ctx context.Context, dataset domain.Dataset, policy domain.RetentionPolicy, now time.Time) error {
	job, err := domain.NewPurgeJob(newID(), dataset.ID, policy.ID, policy.Version, s.maxAttempts, newID(), now)
	if err != nil {
		return err
	}
	job.ScheduledAt = &now
	if err := job.TransitionTo(domain.PurgeJobScheduled, now); err != nil {
		return err
	}
	// 需要审批的任务在调度后立即停留于待审批状态，直到显式批准；
	// 任何抢占入口都不得将待审批任务交给执行器。
	if policy.RequiresApproval {
		if err := job.TransitionTo(domain.PurgeJobAwaitingApproval, now); err != nil {
			return err
		}
	}
	details := map[string]any{"dataset_id": dataset.ID, "policy_id": policy.ID, "requires_approval": policy.RequiresApproval}
	return s.audit(ctx, "purge_job", job.ID, domain.AuditActionPurgeJobCreated, details, func(repo store.Repository) error {
		return repo.CreatePurgeJob(ctx, *job)
	})
}

// Run 启动评估循环，直到上下文取消。
func (s *EvaluationService) Run(ctx context.Context) {
	ticker := time.NewTicker(s.evaluateEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			slog.Info("资格评估器已停止")
			return
		case <-ticker.C:
			if created, err := s.RunOnce(ctx); err != nil {
				slog.Error("资格评估失败", "error", err)
			} else if created > 0 {
				slog.Info("资格评估完成", "created", created)
			}
		}
	}
}
