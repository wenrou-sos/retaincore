package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"retaincore/internal/domain"
)

const exceptionColumns = "id, dataset_id, policy_id, retention_duration_ns, reason, status, created_at, reviewed_at"

// CreateException 持久化一条策略例外。
func (s *Store) CreateException(ctx context.Context, exception domain.Exception) error {
	_, err := s.db.ExecContext(ctx, `
INSERT INTO exceptions (id, dataset_id, policy_id, retention_duration_ns, reason, status, created_at, reviewed_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		exception.ID, exception.DatasetID, exception.PolicyID, int64(exception.RetentionDuration),
		exception.Reason, string(exception.Status), encodeTime(exception.CreatedAt), nullableTime(exception.ReviewedAt))
	return translateConstraint(err, "策略例外", exception.ID)
}

// ListExceptions 返回全部策略例外，按创建时间倒序。
func (s *Store) ListExceptions(ctx context.Context) ([]domain.Exception, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT "+exceptionColumns+" FROM exceptions ORDER BY created_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []domain.Exception
	for rows.Next() {
		exception, err := scanException(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, exception)
	}
	return result, rows.Err()
}

// GetException 按标识符加载策略例外。
func (s *Store) GetException(ctx context.Context, id string) (domain.Exception, error) {
	var exception domain.Exception
	var created string
	var reviewed sql.NullString
	err := s.db.QueryRowContext(ctx, `
SELECT id, dataset_id, policy_id, retention_duration_ns, reason, status, created_at, reviewed_at
FROM exceptions WHERE id = ?`, id).
		Scan(&exception.ID, &exception.DatasetID, &exception.PolicyID, &exception.RetentionDuration,
			&exception.Reason, &exception.Status, &created, &reviewed)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Exception{}, &domain.NotFoundError{Resource: "策略例外", ID: id}
	}
	if err != nil {
		return domain.Exception{}, err
	}
	if exception.CreatedAt, err = parseTime(created); err != nil {
		return domain.Exception{}, err
	}
	if exception.ReviewedAt, err = parseNullableTime(reviewed); err != nil {
		return domain.Exception{}, err
	}
	return exception, nil
}

// GetActiveException 返回数据集最新一条已批准的例外；不存在返回 NotFound。
func (s *Store) GetActiveException(ctx context.Context, datasetID string) (domain.Exception, error) {
	var exception domain.Exception
	var created string
	var reviewed sql.NullString
	err := s.db.QueryRowContext(ctx, `
SELECT id, dataset_id, policy_id, retention_duration_ns, reason, status, created_at, reviewed_at
FROM exceptions WHERE dataset_id = ? AND status = 'approved'
ORDER BY created_at DESC LIMIT 1`, datasetID).
		Scan(&exception.ID, &exception.DatasetID, &exception.PolicyID, &exception.RetentionDuration,
			&exception.Reason, &exception.Status, &created, &reviewed)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Exception{}, &domain.NotFoundError{Resource: "策略例外", ID: datasetID}
	}
	if err != nil {
		return domain.Exception{}, err
	}
	if exception.CreatedAt, err = parseTime(created); err != nil {
		return domain.Exception{}, err
	}
	if exception.ReviewedAt, err = parseNullableTime(reviewed); err != nil {
		return domain.Exception{}, err
	}
	return exception, nil
}

// SetExceptionStatus 更新例外审批状态，状态迁移由服务层校验。
func (s *Store) SetExceptionStatus(ctx context.Context, id string, status domain.ExceptionStatus, now time.Time) error {
	res, err := s.db.ExecContext(ctx, "UPDATE exceptions SET status = ?, reviewed_at = ? WHERE id = ?", string(status), nullableTime(&now), id)
	if err != nil {
		return err
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return &domain.NotFoundError{Resource: "策略例外", ID: id}
	}
	return nil
}

func scanException(scanner interface{ Scan(...any) error }) (domain.Exception, error) {
	var exception domain.Exception
	var created string
	var reviewed sql.NullString
	if err := scanner.Scan(&exception.ID, &exception.DatasetID, &exception.PolicyID, &exception.RetentionDuration,
		&exception.Reason, &exception.Status, &created, &reviewed); err != nil {
		return domain.Exception{}, err
	}
	parsed, err := parseTime(created)
	if err != nil {
		return domain.Exception{}, err
	}
	exception.CreatedAt = parsed
	exception.ReviewedAt, err = parseNullableTime(reviewed)
	return exception, err
}
