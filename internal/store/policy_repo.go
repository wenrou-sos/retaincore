package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"retaincore/internal/domain"
)

const policyColumns = "id, name, description, retention_duration_ns, purge_method, requires_approval, review_days, status, version, created_at, updated_at"

// CreatePolicy 持久化一条策略。
func (s *Store) CreatePolicy(ctx context.Context, policy domain.RetentionPolicy) error {
	_, err := s.db.ExecContext(ctx, `
INSERT INTO retention_policies (id, name, description, retention_duration_ns, purge_method, requires_approval, review_days, status, version, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		policy.ID, policy.Name, policy.Description, int64(policy.RetentionDuration), string(policy.PurgeMethod),
		boolInt(policy.RequiresApproval), policy.ReviewDays, string(policy.Status), policy.Version,
		encodeTime(policy.CreatedAt), encodeTime(policy.UpdatedAt))
	return translateConstraint(err, "保留策略", policy.ID)
}

// GetPolicy 按标识符加载策略。
func (s *Store) GetPolicy(ctx context.Context, id string) (domain.RetentionPolicy, error) {
	var policy domain.RetentionPolicy
	var created, updated string
	err := s.db.QueryRowContext(ctx, "SELECT "+policyColumns+" FROM retention_policies WHERE id = ?", id).
		Scan(&policy.ID, &policy.Name, &policy.Description, &policy.RetentionDuration, &policy.PurgeMethod,
			&policy.RequiresApproval, &policy.ReviewDays, &policy.Status, &policy.Version, &created, &updated)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.RetentionPolicy{}, &domain.NotFoundError{Resource: "保留策略", ID: id}
	}
	if err != nil {
		return domain.RetentionPolicy{}, err
	}
	if policy.CreatedAt, err = parseTime(created); err != nil {
		return domain.RetentionPolicy{}, err
	}
	if policy.UpdatedAt, err = parseTime(updated); err != nil {
		return domain.RetentionPolicy{}, err
	}
	return policy, nil
}

// ListPolicies 返回全部策略，按创建时间倒序。
func (s *Store) ListPolicies(ctx context.Context) ([]domain.RetentionPolicy, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT "+policyColumns+" FROM retention_policies ORDER BY created_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []domain.RetentionPolicy
	for rows.Next() {
		var policy domain.RetentionPolicy
		var created, updated string
		if err := rows.Scan(&policy.ID, &policy.Name, &policy.Description, &policy.RetentionDuration, &policy.PurgeMethod,
			&policy.RequiresApproval, &policy.ReviewDays, &policy.Status, &policy.Version, &created, &updated); err != nil {
			return nil, err
		}
		if policy.CreatedAt, err = parseTime(created); err != nil {
			return nil, err
		}
		if policy.UpdatedAt, err = parseTime(updated); err != nil {
			return nil, err
		}
		result = append(result, policy)
	}
	return result, rows.Err()
}

// SetPolicyStatus 更新策略生命周期状态，状态迁移由服务层校验。
func (s *Store) SetPolicyStatus(ctx context.Context, id string, status domain.PolicyStatus, now time.Time) error {
	res, err := s.db.ExecContext(ctx, "UPDATE retention_policies SET status = ?, updated_at = ? WHERE id = ?", string(status), encodeTime(now), id)
	if err != nil {
		return err
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return &domain.NotFoundError{Resource: "保留策略", ID: id}
	}
	return nil
}

// CreateBinding 持久化一条策略绑定历史。
func (s *Store) CreateBinding(ctx context.Context, binding domain.PolicyBinding) error {
	_, err := s.db.ExecContext(ctx, `
INSERT INTO policy_bindings (dataset_id, policy_id, policy_version, effective_at, created_at)
VALUES (?, ?, ?, ?, ?)`,
		binding.DatasetID, binding.PolicyID, binding.PolicyVersion, encodeTime(binding.EffectiveAt), encodeTime(binding.CreatedAt))
	return translateConstraint(err, "策略绑定", binding.DatasetID)
}

// CurrentPolicyForDataset 返回数据集当前绑定的活动策略；无绑定返回 NotFound。
func (s *Store) CurrentPolicyForDataset(ctx context.Context, datasetID string) (domain.RetentionPolicy, error) {
	var policy domain.RetentionPolicy
	var created, updated string
	err := s.db.QueryRowContext(ctx, `
SELECT p.id, p.name, p.description, p.retention_duration_ns, p.purge_method, p.requires_approval, p.review_days, p.status, p.version, p.created_at, p.updated_at
FROM policy_bindings b
JOIN retention_policies p ON p.id = b.policy_id
WHERE b.dataset_id = ? AND p.status = 'active'
ORDER BY b.effective_at DESC
LIMIT 1`, datasetID).
		Scan(&policy.ID, &policy.Name, &policy.Description, &policy.RetentionDuration, &policy.PurgeMethod,
			&policy.RequiresApproval, &policy.ReviewDays, &policy.Status, &policy.Version, &created, &updated)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.RetentionPolicy{}, &domain.NotFoundError{Resource: "策略绑定", ID: datasetID}
	}
	if err != nil {
		return domain.RetentionPolicy{}, err
	}
	if policy.CreatedAt, err = parseTime(created); err != nil {
		return domain.RetentionPolicy{}, err
	}
	if policy.UpdatedAt, err = parseTime(updated); err != nil {
		return domain.RetentionPolicy{}, err
	}
	return policy, nil
}

// ListBindings 返回数据集的历史绑定记录。
func (s *Store) ListBindings(ctx context.Context, datasetID string) ([]domain.PolicyBinding, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT dataset_id, policy_id, policy_version, effective_at, created_at
FROM policy_bindings WHERE dataset_id = ? ORDER BY effective_at DESC`, datasetID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []domain.PolicyBinding
	for rows.Next() {
		var binding domain.PolicyBinding
		var effective, created string
		if err := rows.Scan(&binding.DatasetID, &binding.PolicyID, &binding.PolicyVersion, &effective, &created); err != nil {
			return nil, err
		}
		if binding.EffectiveAt, err = parseTime(effective); err != nil {
			return nil, err
		}
		if binding.CreatedAt, err = parseTime(created); err != nil {
			return nil, err
		}
		result = append(result, binding)
	}
	return result, rows.Err()
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}
