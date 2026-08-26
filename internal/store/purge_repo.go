package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"retaincore/internal/domain"
)

const purgeJobColumns = "id, dataset_id, policy_id, policy_version, idempotency_key, state, attempt_count, max_attempts, scheduled_at, executed_at, completed_at, evidence_digest, last_error, created_at, updated_at"

// CreatePurgeJob 持久化一条清除任务。
func (s *Store) CreatePurgeJob(ctx context.Context, job domain.PurgeJob) error {
	_, err := s.db.ExecContext(ctx, `
INSERT INTO purge_jobs (id, dataset_id, policy_id, policy_version, idempotency_key, state, attempt_count, max_attempts, scheduled_at, executed_at, completed_at, evidence_digest, last_error, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		job.ID, job.DatasetID, job.PolicyID, job.PolicyVersion, job.IdempotencyKey, string(job.State),
		job.AttemptCount, job.MaxAttempts, nullableTime(job.ScheduledAt), nullableTime(job.ExecutedAt),
		nullableTime(job.CompletedAt), job.EvidenceDigest, job.LastError, encodeTime(job.CreatedAt), encodeTime(job.UpdatedAt))
	return translateConstraint(err, "清除任务", job.ID)
}

// GetPurgeJob 按标识符加载清除任务。
func (s *Store) GetPurgeJob(ctx context.Context, id string) (domain.PurgeJob, error) {
	var job domain.PurgeJob
	var scheduled, executed, completed sql.NullString
	var created, updated string
	err := s.db.QueryRowContext(ctx, "SELECT "+purgeJobColumns+" FROM purge_jobs WHERE id = ?", id).
		Scan(&job.ID, &job.DatasetID, &job.PolicyID, &job.PolicyVersion, &job.IdempotencyKey, &job.State,
			&job.AttemptCount, &job.MaxAttempts, &scheduled, &executed, &completed, &job.EvidenceDigest, &job.LastError, &created, &updated)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.PurgeJob{}, &domain.NotFoundError{Resource: "清除任务", ID: id}
	}
	if err != nil {
		return domain.PurgeJob{}, err
	}
	return finalizePurgeJob(job, scheduled, executed, completed, created, updated)
}

// ListPurgeJobs 按过滤条件分页查询清除任务。
func (s *Store) ListPurgeJobs(ctx context.Context, filter PurgeJobFilter) ([]domain.PurgeJob, error) {
	query := "SELECT " + purgeJobColumns + " FROM purge_jobs"
	var conditions []string
	var args []any
	if filter.DatasetID != "" {
		conditions = append(conditions, "dataset_id = ?")
		args = append(args, filter.DatasetID)
	}
	if filter.State != "" {
		conditions = append(conditions, "state = ?")
		args = append(args, string(filter.State))
	}
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}
	query += " ORDER BY created_at DESC LIMIT ? OFFSET ?"
	args = append(args, filter.Limit, filter.Offset)

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []domain.PurgeJob
	for rows.Next() {
		var job domain.PurgeJob
		var scheduled, executed, completed sql.NullString
		var created, updated string
		if err := rows.Scan(&job.ID, &job.DatasetID, &job.PolicyID, &job.PolicyVersion, &job.IdempotencyKey, &job.State,
			&job.AttemptCount, &job.MaxAttempts, &scheduled, &executed, &completed, &job.EvidenceDigest, &job.LastError, &created, &updated); err != nil {
			return nil, err
		}
		parsed, err := finalizePurgeJob(job, scheduled, executed, completed, created, updated)
		if err != nil {
			return nil, err
		}
		result = append(result, parsed)
	}
	return result, rows.Err()
}

// HasOpenPurgeJob 判断数据集是否已存在未完成的清除任务，用于评估幂等。
func (s *Store) HasOpenPurgeJob(ctx context.Context, datasetID string) (bool, error) {
	var count int
	err := s.db.QueryRowContext(ctx, `
SELECT COUNT(*) FROM purge_jobs
WHERE dataset_id = ? AND state IN ('pending', 'scheduled', 'awaiting_approval', 'approved', 'running')`, datasetID).Scan(&count)
	return count > 0, err
}

// SetPurgeJobState 通用状态更新，状态迁移由服务层完成领域校验。
func (s *Store) SetPurgeJobState(ctx context.Context, id string, state domain.PurgeJobState, now time.Time) error {
	res, err := s.db.ExecContext(ctx, "UPDATE purge_jobs SET state = ?, updated_at = ? WHERE id = ?", string(state), encodeTime(now), id)
	if err != nil {
		return err
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return &domain.NotFoundError{Resource: "清除任务", ID: id}
	}
	return nil
}

// ClaimPurgeJobs 原子抢占可执行任务，避免多个执行协程重复处理同一任务。
// 仅抢占 scheduled_at 已到达（或无调度时间）的 scheduled 任务，以及批准后立即可执行的 approved 任务；
// 未到调度时间的任务不会被选中，状态保持不变。抢占时保留原有 scheduled_at，仅递增尝试次数。
func (s *Store) ClaimPurgeJobs(ctx context.Context, now time.Time, limit int) ([]domain.PurgeJob, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT id FROM purge_jobs
WHERE state = 'approved'
   OR (state = 'scheduled' AND (scheduled_at IS NULL OR scheduled_at <= ?))
ORDER BY updated_at ASC LIMIT ?`, encodeTime(now), limit)
	if err != nil {
		return nil, err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}

	var claimed []domain.PurgeJob
	for _, id := range ids {
		res, err := s.db.ExecContext(ctx, `
		UPDATE purge_jobs SET state = 'running', executed_at = ?, attempt_count = attempt_count + 1, updated_at = ?
WHERE id = ? AND state IN ('scheduled', 'approved')`, encodeTime(now), encodeTime(now), id)
		if err != nil {
			return nil, err
		}
		if affected, _ := res.RowsAffected(); affected != 1 {
			continue
		}
		job, err := s.GetPurgeJob(ctx, id)
		if err != nil {
			return nil, err
		}
		claimed = append(claimed, job)
	}
	return claimed, nil
}

// CompletePurgeJob 将运行中的任务标记为完成并写入证据摘要。
func (s *Store) CompletePurgeJob(ctx context.Context, id, evidence string, now time.Time) error {
	res, err := s.db.ExecContext(ctx, `
UPDATE purge_jobs SET state = 'completed', completed_at = ?, evidence_digest = ?, updated_at = ?
WHERE id = ? AND state = 'running'`, encodeTime(now), evidence, encodeTime(now), id)
	if err != nil {
		return err
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return &domain.ConflictError{Resource: "清除任务", ID: id, Message: "清除任务已不在运行中"}
	}
	return nil
}

// FailPurgeJob 将运行中的任务标记为失败，并决定是否自动回到 scheduled 重试。
func (s *Store) FailPurgeJob(ctx context.Context, id, message string, now time.Time) (bool, error) {
	res, err := s.db.ExecContext(ctx, `
UPDATE purge_jobs SET last_error = ?, updated_at = ?,
    state = CASE WHEN attempt_count < max_attempts THEN 'scheduled' ELSE 'failed' END
WHERE id = ? AND state = 'running'`, message, encodeTime(now), id)
	if err != nil {
		return false, err
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return false, nil
	}
	job, err := s.GetPurgeJob(ctx, id)
	if err != nil {
		return false, err
	}
	return job.State == domain.PurgeJobScheduled, nil
}

// ApprovePurgeJob 批准待审批任务，将其推进到 approved。
func (s *Store) ApprovePurgeJob(ctx context.Context, id string, now time.Time) error {
	res, err := s.db.ExecContext(ctx, "UPDATE purge_jobs SET state = 'approved', updated_at = ? WHERE id = ? AND state = 'awaiting_approval'", encodeTime(now), id)
	if err != nil {
		return err
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return &domain.ConflictError{Resource: "清除任务", ID: id, Message: "任务不在待审批状态"}
	}
	return nil
}

// CancelPurgeJob 取消处于可取消状态的任务。
func (s *Store) CancelPurgeJob(ctx context.Context, id string, now time.Time) error {
	res, err := s.db.ExecContext(ctx, `
UPDATE purge_jobs SET state = 'cancelled', updated_at = ?
WHERE id = ? AND state IN ('scheduled', 'awaiting_approval', 'approved')`, encodeTime(now), id)
	if err != nil {
		return err
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return &domain.ConflictError{Resource: "清除任务", ID: id, Message: "任务不在可取消状态"}
	}
	return nil
}

// CancelOpenJobsForDataset 取消某数据集所有处于可取消状态的清除任务，返回取消数量。
func (s *Store) CancelOpenJobsForDataset(ctx context.Context, datasetID string, now time.Time) (int, error) {
	res, err := s.db.ExecContext(ctx, `
UPDATE purge_jobs SET state = 'cancelled', updated_at = ?
WHERE dataset_id = ? AND state IN ('scheduled', 'awaiting_approval', 'approved')`, encodeTime(now), datasetID)
	if err != nil {
		return 0, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}
	return int(affected), nil
}

func finalizePurgeJob(job domain.PurgeJob, scheduled, executed, completed sql.NullString, created, updated string) (domain.PurgeJob, error) {
	var err error
	if job.ScheduledAt, err = parseNullableTime(scheduled); err != nil {
		return domain.PurgeJob{}, err
	}
	if job.ExecutedAt, err = parseNullableTime(executed); err != nil {
		return domain.PurgeJob{}, err
	}
	if job.CompletedAt, err = parseNullableTime(completed); err != nil {
		return domain.PurgeJob{}, err
	}
	if job.CreatedAt, err = parseTime(created); err != nil {
		return domain.PurgeJob{}, err
	}
	if job.UpdatedAt, err = parseTime(updated); err != nil {
		return domain.PurgeJob{}, err
	}
	return job, nil
}
