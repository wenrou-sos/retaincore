package service

import (
	"context"

	"retaincore/internal/domain"
	"retaincore/internal/store"
)

// Overview 汇总治理控制台的各项指标。
type Overview struct {
	Datasets           int `json:"datasets"`
	ActiveDatasets     int `json:"active_datasets"`
	ArchivedDatasets   int `json:"archived_datasets"`
	PurgedDatasets     int `json:"purged_datasets"`
	ActivePolicies     int `json:"active_policies"`
	ActiveHolds        int `json:"active_holds"`
	OpenPurgeJobs      int `json:"open_purge_jobs"`
	AwaitingApproval   int `json:"awaiting_approval"`
	CompletedPurgeJobs int `json:"completed_purge_jobs"`
}

// QueryService 提供只读查询与总览聚合。
type QueryService struct {
	*base
}

// Overview 聚合返回控制台总览指标。
func (s *QueryService) Overview(ctx context.Context) (Overview, error) {
	var result Overview
	datasets, err := s.repo.ListDatasets(ctx, store.DatasetFilter{Limit: 10000})
	if err != nil {
		return result, err
	}
	for _, dataset := range datasets {
		result.Datasets++
		switch dataset.Status {
		case domain.DatasetStatusActive:
			result.ActiveDatasets++
		case domain.DatasetStatusArchived:
			result.ArchivedDatasets++
		case domain.DatasetStatusPurged:
			result.PurgedDatasets++
		}
	}

	policies, err := s.repo.ListPolicies(ctx)
	if err != nil {
		return result, err
	}
	for _, policy := range policies {
		if policy.Status == domain.PolicyStatusActive {
			result.ActivePolicies++
		}
	}

	holds, err := s.repo.ListHolds(ctx)
	if err != nil {
		return result, err
	}
	now := s.clock.Now()
	for _, hold := range holds {
		if hold.IsActiveAt(now) {
			result.ActiveHolds++
		}
	}

	jobs, err := s.repo.ListPurgeJobs(ctx, store.PurgeJobFilter{Limit: 10000})
	if err != nil {
		return result, err
	}
	for _, job := range jobs {
		switch job.State {
		case domain.PurgeJobAwaitingApproval:
			result.AwaitingApproval++
			result.OpenPurgeJobs++
		case domain.PurgeJobPending, domain.PurgeJobScheduled, domain.PurgeJobApproved, domain.PurgeJobRunning:
			result.OpenPurgeJobs++
		case domain.PurgeJobCompleted:
			result.CompletedPurgeJobs++
		}
	}
	return result, nil
}

// ListAudit 分页查询审计轨迹。
func (s *QueryService) ListAudit(ctx context.Context, entityType, entityID string, limit, offset int) ([]domain.AuditRecord, error) {
	// 标识符可以在不同实体类型间复用，因此同时指定两个条件时仅按标识符查询。
	// 调用方仍可通过只传 entity_type 获取某类实体的完整轨迹。
	if entityType != "" && entityID != "" {
		entityType = ""
	}
	limit, offset = normalizePage(limit, offset)
	return s.repo.ListAudit(ctx, store.AuditFilter{EntityType: entityType, EntityID: entityID, Limit: limit, Offset: offset})
}

// ListPurgeJobs 分页查询清除任务。
func (s *QueryService) ListPurgeJobs(ctx context.Context, datasetID string, state domain.PurgeJobState, limit, offset int) ([]domain.PurgeJob, error) {
	limit, offset = normalizePage(limit, offset)
	return s.repo.ListPurgeJobs(ctx, store.PurgeJobFilter{DatasetID: datasetID, State: state, Limit: limit, Offset: offset})
}

// normalizePage 约束分页参数到安全范围。
func normalizePage(limit, offset int) (int, int) {
	if limit <= 0 {
		limit = 100
	}
	if limit > 1000 {
		limit = 1000
	}
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}
