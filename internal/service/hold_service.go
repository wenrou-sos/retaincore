package service

import (
	"context"
	"time"

	"retaincore/internal/domain"
	"retaincore/internal/store"
)

// HoldService 提供保留冻结的创建与释放用例。
type HoldService struct {
	*base
}

// Create 创建保留冻结，校验数据集存在，并取消其未完成的清除任务。
func (s *HoldService) Create(ctx context.Context, name, reason string, datasetIDs []string, expiresAt *time.Time) (domain.LegalHold, error) {
	for _, datasetID := range datasetIDs {
		if _, err := s.repo.GetDataset(ctx, datasetID); err != nil {
			return domain.LegalHold{}, err
		}
	}
	hold, err := domain.NewLegalHold(newID(), name, reason, datasetIDs, expiresAt, s.clock.Now())
	if err != nil {
		return domain.LegalHold{}, err
	}
	details := map[string]any{"name": hold.Name, "dataset_count": len(hold.DatasetIDs)}
	err = s.audit(ctx, "hold", hold.ID, domain.AuditActionHoldCreated, details, func(repo store.Repository) error {
		if err := repo.CreateHold(ctx, *hold); err != nil {
			return err
		}
		if len(hold.DatasetIDs) > 0 {
			datasetID := hold.DatasetIDs[0]
			if _, err := repo.CancelOpenJobsForDataset(ctx, datasetID, s.clock.Now()); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return domain.LegalHold{}, err
	}
	return *hold, nil
}

// List 返回全部保留冻结。
func (s *HoldService) List(ctx context.Context) ([]domain.LegalHold, error) {
	return s.repo.ListHolds(ctx)
}

// Release 释放保留冻结，冻结为终态。
func (s *HoldService) Release(ctx context.Context, id string) error {
	hold, err := s.repo.GetHold(ctx, id)
	if err != nil {
		return err
	}
	if err := hold.Release(s.clock.Now()); err != nil {
		return err
	}
	return s.audit(ctx, "hold", id, domain.AuditActionHoldReleased, nil, func(repo store.Repository) error {
		return repo.SetHoldStatus(ctx, id, hold.Status, s.clock.Now())
	})
}
