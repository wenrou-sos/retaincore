package service

import (
	"context"

	"retaincore/internal/domain"
	"retaincore/internal/store"
)

// DatasetService 提供数据集登记、生命周期迁移与策略绑定等用例。
type DatasetService struct {
	*base
}

// Create 校验并登记一个数据集。
func (s *DatasetService) Create(ctx context.Context, id, name, category string, classification domain.Classification, owner string) (domain.Dataset, error) {
	dataset, err := domain.NewDataset(id, name, category, classification, owner, s.clock.Now())
	if err != nil {
		return domain.Dataset{}, err
	}
	details := map[string]any{
		"name":           dataset.Name,
		"category":       dataset.Category,
		"classification": string(dataset.Classification),
	}
	err = s.audit(ctx, "dataset", dataset.ID, domain.AuditActionDatasetCreated, details, func(repo store.Repository) error {
		return repo.CreateDataset(ctx, *dataset)
	})
	if err != nil {
		return domain.Dataset{}, err
	}
	return *dataset, nil
}

// Get 加载数据集详情。
func (s *DatasetService) Get(ctx context.Context, id string) (domain.Dataset, error) {
	return s.repo.GetDataset(ctx, id)
}

// List 分页查询数据集。
func (s *DatasetService) List(ctx context.Context, category string, status domain.DatasetStatus, limit, offset int) ([]domain.Dataset, error) {
	limit, offset = normalizePage(limit, offset)
	return s.repo.ListDatasets(ctx, store.DatasetFilter{Category: category, Status: status, Limit: limit, Offset: offset})
}

// Archive 归档数据集，归档可逆。
func (s *DatasetService) Archive(ctx context.Context, id string) error {
	dataset, err := s.repo.GetDataset(ctx, id)
	if err != nil {
		return err
	}
	if err := dataset.Archive(); err != nil {
		return err
	}
	return s.audit(ctx, "dataset", id, domain.AuditActionDatasetArchived, nil, func(repo store.Repository) error {
		return repo.SetDatasetStatus(ctx, id, dataset.Status, s.clock.Now())
	})
}

// Restore 将归档数据集恢复为活动。
func (s *DatasetService) Restore(ctx context.Context, id string) error {
	dataset, err := s.repo.GetDataset(ctx, id)
	if err != nil {
		return err
	}
	if err := dataset.Restore(); err != nil {
		return err
	}
	return s.audit(ctx, "dataset", id, domain.AuditActionDatasetRestored, nil, func(repo store.Repository) error {
		return repo.SetDatasetStatus(ctx, id, dataset.Status, s.clock.Now())
	})
}

// Bind 将数据集绑定到一条活动策略，并记录绑定历史。
func (s *DatasetService) Bind(ctx context.Context, datasetID, policyID string) (domain.PolicyBinding, error) {
	if _, err := s.repo.GetDataset(ctx, datasetID); err != nil {
		return domain.PolicyBinding{}, err
	}
	policy, err := s.repo.GetPolicy(ctx, policyID)
	if err != nil {
		return domain.PolicyBinding{}, err
	}
	if policy.Status != domain.PolicyStatusActive {
		return domain.PolicyBinding{}, &domain.ConflictError{Resource: "保留策略", ID: policyID, Message: "只能绑定已激活的策略"}
	}
	binding, err := domain.NewPolicyBinding(datasetID, policyID, policy.Version, s.clock.Now())
	if err != nil {
		return domain.PolicyBinding{}, err
	}
	details := map[string]any{"policy_id": policyID, "policy_version": policy.Version}
	err = s.audit(ctx, "binding", datasetID, domain.AuditActionBindingCreated, details, func(repo store.Repository) error {
		return repo.CreateBinding(ctx, *binding)
	})
	if err != nil {
		return domain.PolicyBinding{}, err
	}
	return *binding, nil
}

// ListBindings 返回数据集的历史绑定。
func (s *DatasetService) ListBindings(ctx context.Context, datasetID string) ([]domain.PolicyBinding, error) {
	return s.repo.ListBindings(ctx, datasetID)
}
