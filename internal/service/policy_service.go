package service

import (
	"context"
	"time"

	"retaincore/internal/domain"
	"retaincore/internal/store"
)

// PolicyService 提供保留策略的起草、激活与退役用例。
type PolicyService struct {
	*base
}

// Create 起草一条保留策略。
func (s *PolicyService) Create(ctx context.Context, id, name, description string, duration time.Duration, method domain.PurgeMethod, requiresApproval bool, reviewDays int) (domain.RetentionPolicy, error) {
	policy, err := domain.NewRetentionPolicy(id, name, description, duration, method, requiresApproval, reviewDays, s.clock.Now())
	if err != nil {
		return domain.RetentionPolicy{}, err
	}
	details := map[string]any{
		"name":               policy.Name,
		"retention_duration": domain.FormatRetentionDuration(policy.RetentionDuration),
		"purge_method":       string(policy.PurgeMethod),
	}
	err = s.audit(ctx, "policy", policy.ID, domain.AuditActionPolicyCreated, details, func(repo store.Repository) error {
		return repo.CreatePolicy(ctx, *policy)
	})
	if err != nil {
		return domain.RetentionPolicy{}, err
	}
	return *policy, nil
}

// Get 加载策略详情。
func (s *PolicyService) Get(ctx context.Context, id string) (domain.RetentionPolicy, error) {
	return s.repo.GetPolicy(ctx, id)
}

// List 返回全部策略。
func (s *PolicyService) List(ctx context.Context) ([]domain.RetentionPolicy, error) {
	return s.repo.ListPolicies(ctx)
}

// Activate 激活草稿策略。
func (s *PolicyService) Activate(ctx context.Context, id string) error {
	policy, err := s.repo.GetPolicy(ctx, id)
	if err != nil {
		return err
	}
	if err := policy.Activate(s.clock.Now()); err != nil {
		return err
	}
	return s.audit(ctx, "policy", id, domain.AuditActionPolicyActivated, nil, func(repo store.Repository) error {
		return repo.SetPolicyStatus(ctx, id, policy.Status, policy.UpdatedAt)
	})
}

// Retire 退役策略。
func (s *PolicyService) Retire(ctx context.Context, id string) error {
	policy, err := s.repo.GetPolicy(ctx, id)
	if err != nil {
		return err
	}
	if err := policy.Retire(s.clock.Now()); err != nil {
		return err
	}
	return s.audit(ctx, "policy", id, domain.AuditActionPolicyRetired, nil, func(repo store.Repository) error {
		return repo.SetPolicyStatus(ctx, id, policy.Status, policy.UpdatedAt)
	})
}
