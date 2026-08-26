package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"retaincore/internal/domain"
)

// CreateHold 持久化保留冻结及其关联的数据集。
func (s *Store) CreateHold(ctx context.Context, hold domain.LegalHold) error {
	if _, err := s.db.ExecContext(ctx, `
INSERT INTO legal_holds (id, name, reason, expires_at, status, created_at, released_at)
VALUES (?, ?, ?, ?, ?, ?, ?)`,
		hold.ID, hold.Name, hold.Reason, nullableTime(hold.ExpiresAt), string(hold.Status), encodeTime(hold.CreatedAt), nullableTime(hold.ReleasedAt)); err != nil {
		return translateConstraint(err, "保留冻结", hold.ID)
	}
	for _, datasetID := range hold.DatasetIDs {
		if _, err := s.db.ExecContext(ctx, "INSERT INTO hold_datasets (hold_id, dataset_id) VALUES (?, ?)", hold.ID, datasetID); err != nil {
			return translateConstraint(err, "保留冻结", hold.ID+"@"+datasetID)
		}
	}
	return nil
}

// ListHolds 返回全部保留冻结，按创建时间倒序。
func (s *Store) ListHolds(ctx context.Context) ([]domain.LegalHold, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id, name, reason, expires_at, status, created_at, released_at FROM legal_holds ORDER BY created_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []domain.LegalHold
	for rows.Next() {
		var hold domain.LegalHold
		var expires sql.NullString
		var created string
		var released sql.NullString
		if err := rows.Scan(&hold.ID, &hold.Name, &hold.Reason, &expires, &hold.Status, &created, &released); err != nil {
			return nil, err
		}
		if hold.CreatedAt, err = parseTime(created); err != nil {
			return nil, err
		}
		if hold.ExpiresAt, err = parseNullableTime(expires); err != nil {
			return nil, err
		}
		if hold.ReleasedAt, err = parseNullableTime(released); err != nil {
			return nil, err
		}
		result = append(result, hold)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for index := range result {
		if err := s.loadHoldDatasets(ctx, &result[index]); err != nil {
			return nil, err
		}
	}
	return result, nil
}

// GetHold 按标识符加载保留冻结及其关联数据集。
func (s *Store) GetHold(ctx context.Context, id string) (domain.LegalHold, error) {
	var hold domain.LegalHold
	var expires sql.NullString
	var created string
	var released sql.NullString
	err := s.db.QueryRowContext(ctx, "SELECT id, name, reason, expires_at, status, created_at, released_at FROM legal_holds WHERE id = ?", id).
		Scan(&hold.ID, &hold.Name, &hold.Reason, &expires, &hold.Status, &created, &released)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.LegalHold{}, &domain.NotFoundError{Resource: "保留冻结", ID: id}
	}
	if err != nil {
		return domain.LegalHold{}, err
	}
	if hold.CreatedAt, err = parseTime(created); err != nil {
		return domain.LegalHold{}, err
	}
	if hold.ExpiresAt, err = parseNullableTime(expires); err != nil {
		return domain.LegalHold{}, err
	}
	if hold.ReleasedAt, err = parseNullableTime(released); err != nil {
		return domain.LegalHold{}, err
	}
	if err := s.loadHoldDatasets(ctx, &hold); err != nil {
		return domain.LegalHold{}, err
	}
	return hold, nil
}

// ActiveHoldsForDataset 返回在指定时刻仍覆盖某数据集的冻结。
func (s *Store) ActiveHoldsForDataset(ctx context.Context, datasetID string, now time.Time) ([]domain.LegalHold, error) {
	holds, err := s.ListHolds(ctx)
	if err != nil {
		return nil, err
	}
	var active []domain.LegalHold
	for _, hold := range holds {
		if hold.IsActiveAt(now) && hold.Covers(datasetID) {
			active = append(active, hold)
		}
	}
	return active, nil
}

// SetHoldStatus 更新冻结状态，状态迁移由服务层校验。
func (s *Store) SetHoldStatus(ctx context.Context, id string, status domain.HoldStatus, now time.Time) error {
	res, err := s.db.ExecContext(ctx, "UPDATE legal_holds SET status = ?, released_at = ? WHERE id = ?", string(status), nullableTime(&now), id)
	if err != nil {
		return err
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return &domain.NotFoundError{Resource: "保留冻结", ID: id}
	}
	return nil
}

func (s *Store) loadHoldDatasets(ctx context.Context, hold *domain.LegalHold) error {
	rows, err := s.db.QueryContext(ctx, "SELECT dataset_id FROM hold_datasets WHERE hold_id = ?", hold.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var datasetID string
		if err := rows.Scan(&datasetID); err != nil {
			return err
		}
		hold.DatasetIDs = append(hold.DatasetIDs, datasetID)
	}
	return rows.Err()
}
