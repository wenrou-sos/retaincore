package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"retaincore/internal/domain"
)

const datasetColumns = "id, name, category, classification, owner, created_at, last_modified_at, status"

// CreateDataset 持久化一个新数据集。
func (s *Store) CreateDataset(ctx context.Context, dataset domain.Dataset) error {
	_, err := s.db.ExecContext(ctx, `
INSERT INTO datasets (id, name, category, classification, owner, created_at, last_modified_at, status)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		dataset.ID, dataset.Name, dataset.Category, string(dataset.Classification),
		dataset.Owner, encodeTime(dataset.CreatedAt), encodeTime(dataset.LastModifiedAt), string(dataset.Status))
	return translateConstraint(err, "数据集", dataset.ID)
}

// GetDataset 按标识符加载数据集。
func (s *Store) GetDataset(ctx context.Context, id string) (domain.Dataset, error) {
	var dataset domain.Dataset
	var created, modified string
	err := s.db.QueryRowContext(ctx, "SELECT "+datasetColumns+" FROM datasets WHERE id = ?", id).
		Scan(&dataset.ID, &dataset.Name, &dataset.Category, &dataset.Classification, &dataset.Owner, &created, &modified, &dataset.Status)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Dataset{}, &domain.NotFoundError{Resource: "数据集", ID: id}
	}
	if err != nil {
		return domain.Dataset{}, err
	}
	dataset.CreatedAt, err = parseTime(created)
	if err != nil {
		return domain.Dataset{}, err
	}
	dataset.LastModifiedAt, err = parseTime(modified)
	if err != nil {
		return domain.Dataset{}, err
	}
	return dataset, nil
}

// ListDatasets 按过滤条件分页查询数据集。
func (s *Store) ListDatasets(ctx context.Context, filter DatasetFilter) ([]domain.Dataset, error) {
	query := "SELECT " + datasetColumns + " FROM datasets"
	var conditions []string
	var args []any
	if filter.Category != "" {
		conditions = append(conditions, "category = ?")
		args = append(args, filter.Category)
	}
	if filter.Status != "" {
		conditions = append(conditions, "status = ?")
		args = append(args, string(filter.Status))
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
	if filter.Offset == 0 {
		defer rows.Close()
	} else {
		rows.Close()
	}

	var result []domain.Dataset
	for rows.Next() {
		var dataset domain.Dataset
		var created, modified string
		if err := rows.Scan(&dataset.ID, &dataset.Name, &dataset.Category, &dataset.Classification, &dataset.Owner, &created, &modified, &dataset.Status); err != nil {
			return nil, err
		}
		if dataset.CreatedAt, err = parseTime(created); err != nil {
			return nil, err
		}
		if dataset.LastModifiedAt, err = parseTime(modified); err != nil {
			return nil, err
		}
		result = append(result, dataset)
	}
	return result, rows.Err()
}

// SetDatasetStatus 更新数据集生命周期状态，状态迁移由服务层校验。
func (s *Store) SetDatasetStatus(ctx context.Context, id string, status domain.DatasetStatus, _ time.Time) error {
	res, err := s.db.ExecContext(ctx, "UPDATE datasets SET status = ? WHERE id = ?", string(status), id)
	if err != nil {
		return err
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return &domain.NotFoundError{Resource: "数据集", ID: id}
	}
	return nil
}
