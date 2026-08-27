package service

import (
	"context"

	"retaincore/internal/domain"
	"retaincore/internal/store"
)

// PurgeJobService 提供清除任务的人工审批与取消用例。
type PurgeJobService struct {
	*base
}

// Approve 批准待审批的清除任务。
func (s *PurgeJobService) Approve(ctx context.Context, id string) error {
	job, err := s.repo.GetPurgeJob(ctx, id)
	if err != nil {
		return err
	}
	if err := job.TransitionTo(domain.PurgeJobApproved, s.clock.Now()); err != nil {
		return err
	}
	return s.audit(ctx, "purge_job", id, domain.AuditActionPurgeJobApproved, nil, func(repo store.Repository) error {
		return repo.ApprovePurgeJob(ctx, id, s.clock.Now())
	})
}

// Cancel 取消处于可取消状态的清除任务。
func (s *PurgeJobService) Cancel(ctx context.Context, id string) error {
	job, err := s.repo.GetPurgeJob(ctx, id)
	if err != nil {
		return err
	}
	if err := job.TransitionTo(domain.PurgeJobCancelled, s.clock.Now()); err != nil {
		return err
	}
	return s.audit(ctx, "purge_job", id, domain.AuditActionPurgeJobCancelled, nil, func(repo store.Repository) error {
		return repo.CancelPurgeJob(ctx, id, s.clock.Now())
	})
}
