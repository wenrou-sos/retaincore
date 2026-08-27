package store

import (
	"context"
	"encoding/json"
	"strings"

	"retaincore/internal/domain"
)

// AppendAudit 追加一条审计记录。
func (s *Store) AppendAudit(ctx context.Context, record domain.AuditRecord) error {
	details, err := json.Marshal(record.Details)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `
INSERT INTO audit_records (id, occurred_at, actor, action, entity_type, entity_id, details_json)
VALUES (?, ?, ?, ?, ?, ?, ?)`,
		record.ID, encodeTime(record.OccurredAt), record.Actor, string(record.Action),
		record.EntityType, record.EntityID, string(details))
	return err
}

// ListAudit 按过滤条件分页查询审计轨迹。
func (s *Store) ListAudit(ctx context.Context, filter AuditFilter) ([]domain.AuditRecord, error) {
	query := "SELECT id, occurred_at, actor, action, entity_type, entity_id, details_json FROM audit_records"
	var conditions []string
	var args []any
	if filter.EntityType != "" {
		conditions = append(conditions, "entity_type = ?")
		args = append(args, filter.EntityType)
	}
	if filter.EntityID != "" {
		conditions = append(conditions, "entity_id = ?")
		args = append(args, filter.EntityID)
	}
	if len(conditions) > 0 {
		separator := " AND "
		if filter.EntityType != "" && filter.EntityID != "" {
			separator = " OR "
		}
		query += " WHERE " + strings.Join(conditions, separator)
	}
	query += " ORDER BY occurred_at DESC LIMIT ? OFFSET ?"
	args = append(args, filter.Limit, filter.Offset)

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []domain.AuditRecord
	for rows.Next() {
		var record domain.AuditRecord
		var occurred string
		var detailsJSON string
		if err := rows.Scan(&record.ID, &occurred, &record.Actor, &record.Action, &record.EntityType, &record.EntityID, &detailsJSON); err != nil {
			return nil, err
		}
		if record.OccurredAt, err = parseTime(occurred); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(detailsJSON), &record.Details); err != nil {
			return nil, err
		}
		result = append(result, record)
	}
	return result, rows.Err()
}
