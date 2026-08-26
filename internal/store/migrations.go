package store

import (
	"context"
	"database/sql"
	"fmt"
)

type migration struct {
	version int
	name    string
	sql     string
}

// migrations 按版本号顺序定义数据库结构变更，任何一步失败都会整体回滚。
var migrations = []migration{
	{
		version: 1,
		name:    "初始化保留治理表结构",
		sql: `
CREATE TABLE datasets (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    category TEXT NOT NULL,
    classification TEXT NOT NULL CHECK (classification IN ('public', 'internal', 'confidential', 'restricted')),
    owner TEXT NOT NULL,
    created_at TEXT NOT NULL,
    last_modified_at TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('active', 'archived', 'purged'))
);
CREATE INDEX datasets_status_idx ON datasets(status);
CREATE INDEX datasets_category_idx ON datasets(category);

CREATE TABLE retention_policies (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    description TEXT NOT NULL,
    retention_duration_ns INTEGER NOT NULL CHECK (retention_duration_ns > 0),
    purge_method TEXT NOT NULL CHECK (purge_method IN ('delete', 'anonymize', 'export_then_delete')),
    requires_approval INTEGER NOT NULL DEFAULT 0,
    review_days INTEGER NOT NULL DEFAULT 0 CHECK (review_days >= 0),
    status TEXT NOT NULL CHECK (status IN ('draft', 'active', 'retired')),
    version INTEGER NOT NULL CHECK (version > 0),
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
CREATE INDEX policies_status_idx ON retention_policies(status);

CREATE TABLE policy_bindings (
    dataset_id TEXT NOT NULL REFERENCES datasets(id),
    policy_id TEXT NOT NULL REFERENCES retention_policies(id),
    policy_version INTEGER NOT NULL CHECK (policy_version > 0),
    effective_at TEXT NOT NULL,
    created_at TEXT NOT NULL,
    PRIMARY KEY (dataset_id, policy_id, effective_at)
);
CREATE INDEX bindings_dataset_idx ON policy_bindings(dataset_id, effective_at DESC);

CREATE TABLE legal_holds (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    reason TEXT NOT NULL,
    expires_at TEXT,
    status TEXT NOT NULL CHECK (status IN ('active', 'released')),
    created_at TEXT NOT NULL,
    released_at TEXT
);

CREATE TABLE hold_datasets (
    hold_id TEXT NOT NULL REFERENCES legal_holds(id) ON DELETE CASCADE,
    dataset_id TEXT NOT NULL REFERENCES datasets(id),
    PRIMARY KEY (hold_id, dataset_id)
);
CREATE INDEX hold_datasets_dataset_idx ON hold_datasets(dataset_id);

CREATE TABLE exceptions (
    id TEXT PRIMARY KEY,
    dataset_id TEXT NOT NULL REFERENCES datasets(id),
    policy_id TEXT NOT NULL REFERENCES retention_policies(id),
    retention_duration_ns INTEGER NOT NULL CHECK (retention_duration_ns > 0),
    reason TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('pending', 'approved', 'rejected', 'revoked')),
    created_at TEXT NOT NULL,
    reviewed_at TEXT
);
CREATE INDEX exceptions_dataset_idx ON exceptions(dataset_id, status);

CREATE TABLE purge_jobs (
    id TEXT PRIMARY KEY,
    dataset_id TEXT NOT NULL REFERENCES datasets(id),
    policy_id TEXT NOT NULL REFERENCES retention_policies(id),
    policy_version INTEGER NOT NULL CHECK (policy_version > 0),
    idempotency_key TEXT NOT NULL UNIQUE,
    state TEXT NOT NULL CHECK (state IN ('pending', 'scheduled', 'awaiting_approval', 'approved', 'running', 'completed', 'failed', 'cancelled')),
    attempt_count INTEGER NOT NULL DEFAULT 0,
    max_attempts INTEGER NOT NULL CHECK (max_attempts > 0),
    scheduled_at TEXT,
    executed_at TEXT,
    completed_at TEXT,
    evidence_digest TEXT NOT NULL DEFAULT '',
    last_error TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
CREATE INDEX purge_jobs_state_idx ON purge_jobs(state, updated_at);
CREATE INDEX purge_jobs_dataset_idx ON purge_jobs(dataset_id);
CREATE UNIQUE INDEX purge_jobs_open_idx ON purge_jobs(dataset_id) WHERE state IN ('pending', 'scheduled', 'awaiting_approval', 'approved', 'running');

CREATE TABLE audit_records (
    id TEXT PRIMARY KEY,
    occurred_at TEXT NOT NULL,
    actor TEXT NOT NULL,
    action TEXT NOT NULL,
    entity_type TEXT NOT NULL,
    entity_id TEXT NOT NULL,
    details_json TEXT NOT NULL
);
CREATE INDEX audit_records_time_idx ON audit_records(occurred_at DESC);
CREATE INDEX audit_records_entity_idx ON audit_records(entity_type, entity_id, occurred_at DESC);
`,
	},
}

func migrate(ctx context.Context, db *sql.DB) error {
	if _, err := db.ExecContext(ctx, `
CREATE TABLE IF NOT EXISTS schema_migrations (
    version INTEGER PRIMARY KEY,
    name TEXT NOT NULL,
    applied_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
)`); err != nil {
		return fmt.Errorf("创建 schema_migrations 失败: %w", err)
	}

	for _, item := range migrations {
		var exists int
		err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM schema_migrations WHERE version = ?", item.version).Scan(&exists)
		if err != nil {
			return fmt.Errorf("检查迁移版本 %d 失败: %w", item.version, err)
		}
		if exists > 0 {
			continue
		}
		tx, err := db.BeginTx(ctx, &sql.TxOptions{})
		if err != nil {
			return fmt.Errorf("开启迁移事务 %d 失败: %w", item.version, err)
		}
		if _, err = tx.ExecContext(ctx, item.sql); err == nil {
			_, err = tx.ExecContext(ctx, "INSERT INTO schema_migrations(version, name) VALUES(?, ?)", item.version, item.name)
		}
		if err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("应用迁移 %d (%s) 失败: %w", item.version, item.name, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("提交迁移 %d 失败: %w", item.version, err)
		}
	}
	return nil
}
