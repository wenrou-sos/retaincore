package service

import (
	"context"
	"time"

	"retaincore/internal/domain"
	"retaincore/internal/store"
)

// ExceptionService 提供策略例外的提交与审批用例。
type ExceptionService struct {
	*base
}

// Create 提交一条策略例外，需校验数据集与活动策略。
func (s *ExceptionService) Create(ctx context.Context, datasetID, policyID string, duration time.Duration, reason string) (domain.Exception, error) {
	if _, err := s.repo.GetDataset(ctx, datasetID); err != nil {
		return domain.Exception{}, err
	}
	policy, err := s.repo.GetPolicy(ctx, policyID)
	if err != nil {
		return domain.Exception{}, err
	}
	if policy.Status != domain.PolicyStatusActive {
		return domain.Exception{}, &domain.ConflictError{Resource: "保留策略", ID: policyID, Message: "例外必须指向已激活的策略"}
	}
	exception, err := domain.NewException(newID(), datasetID, policyID, duration, reason, s.clock.Now())
	if err != nil {
		return domain.Exception{}, err
	}
	details := map[string]any{"dataset_id": datasetID, "retention_duration": domain.FormatRetentionDuration(duration)}
	err = s.audit(ctx, "exception", exception.ID, domain.AuditActionExceptionCreated, details, func(repo store.Repository) error {
		return repo.CreateException(ctx, *exception)
	})
	if err != nil {
		return domain.Exception{}, err
	}
	return *exception, nil
}

// List 返回全部策略例外。
func (s *ExceptionService) List(ctx context.Context) ([]domain.Exception, error) {
	return s.repo.ListExceptions(ctx)
}

// Approve 批准待审批的例外。
func (s *ExceptionService) Approve(ctx context.Context, id string) error {
	return s.transition(ctx, id, domain.AuditActionExceptionApproved, func(e *domain.Exception) error {
		return e.Approve(s.clock.Now())
	})
}

// Reject 驳回待审批的例外。
func (s *ExceptionService) Reject(ctx context.Context, id string) error {
	return s.transition(ctx, id, domain.AuditActionExceptionRejected, func(e *domain.Exception) error {
		return e.Reject(s.clock.Now())
	})
}

// Revoke 撤销已批准的例外。
func (s *ExceptionService) Revoke(ctx context.Context, id string) error {
	return s.transition(ctx, id, domain.AuditActionExceptionRevoked, func(e *domain.Exception) error {
		return e.Revoke(s.clock.Now())
	})
}

func (s *ExceptionService) transition(ctx context.Context, id string, action domain.AuditAction, mutate func(*domain.Exception) error) error {
	exception, err := s.repo.GetException(ctx, id)
	if err != nil {
		return err
	}
	if err := mutate(&exception); err != nil {
		return err
	}
	return s.audit(ctx, "exception", id, action, nil, func(repo store.Repository) error {
		return repo.SetExceptionStatus(ctx, id, exception.Status, s.clock.Now())
	})
}
