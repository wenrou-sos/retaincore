package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"retaincore/internal/domain"

	_ "modernc.org/sqlite"
)

// dbtx 抽象 *sql.DB 与 *sql.Tx 的公共查询能力，便于在事务内复用仓储实现。
type dbtx interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

// Repository 是服务层依赖的持久化接口，由 Store 实现。
type Repository interface {
	Ping(context.Context) error

	CreateDataset(context.Context, domain.Dataset) error
	GetDataset(context.Context, string) (domain.Dataset, error)
	ListDatasets(context.Context, DatasetFilter) ([]domain.Dataset, error)
	SetDatasetStatus(context.Context, string, domain.DatasetStatus, time.Time) error

	CreatePolicy(context.Context, domain.RetentionPolicy) error
	GetPolicy(context.Context, string) (domain.RetentionPolicy, error)
	ListPolicies(context.Context) ([]domain.RetentionPolicy, error)
	SetPolicyStatus(context.Context, string, domain.PolicyStatus, time.Time) error

	CreateBinding(context.Context, domain.PolicyBinding) error
	CurrentPolicyForDataset(context.Context, string) (domain.RetentionPolicy, error)
	ListBindings(context.Context, string) ([]domain.PolicyBinding, error)

	CreateHold(context.Context, domain.LegalHold) error
	GetHold(context.Context, string) (domain.LegalHold, error)
	ListHolds(context.Context) ([]domain.LegalHold, error)
	ActiveHoldsForDataset(context.Context, string, time.Time) ([]domain.LegalHold, error)
	SetHoldStatus(context.Context, string, domain.HoldStatus, time.Time) error

	CreateException(context.Context, domain.Exception) error
	GetException(context.Context, string) (domain.Exception, error)
	ListExceptions(context.Context) ([]domain.Exception, error)
	GetActiveException(context.Context, string) (domain.Exception, error)
	SetExceptionStatus(context.Context, string, domain.ExceptionStatus, time.Time) error

	CreatePurgeJob(context.Context, domain.PurgeJob) error
	GetPurgeJob(context.Context, string) (domain.PurgeJob, error)
	ListPurgeJobs(context.Context, PurgeJobFilter) ([]domain.PurgeJob, error)
	HasOpenPurgeJob(context.Context, string) (bool, error)
	SetPurgeJobState(context.Context, string, domain.PurgeJobState, time.Time) error
	ClaimPurgeJobs(context.Context, time.Time, int) ([]domain.PurgeJob, error)
	CompletePurgeJob(context.Context, string, string, time.Time) error
	FailPurgeJob(context.Context, string, string, time.Time) (bool, error)
	ApprovePurgeJob(context.Context, string, time.Time) error
	CancelPurgeJob(context.Context, string, time.Time) error
	CancelOpenJobsForDataset(context.Context, string, time.Time) (int, error)

	AppendAudit(context.Context, domain.AuditRecord) error
	ListAudit(context.Context, AuditFilter) ([]domain.AuditRecord, error)
}

// Store 是 Repository 的 SQLite 实现，持有连接池根连接。
type Store struct {
	db   dbtx
	root *sql.DB
}

// Open 打开数据库、应用迁移并返回可用仓储。
func Open(ctx context.Context, path string) (*Store, error) {
	dsn := path
	if path == ":memory:" {
		dsn = "file:retaincore-memory?mode=memory&cache=shared"
	} else if !strings.HasPrefix(path, "file:") {
		dsn = "file:" + path
	}
	dsn += delimiter(dsn) + "_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)"

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("打开 SQLite 失败: %w", err)
	}
	db.SetMaxOpenConns(8)
	db.SetMaxIdleConns(4)
	db.SetConnMaxIdleTime(5 * time.Minute)
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("连接 SQLite 失败: %w", err)
	}
	if err := migrate(ctx, db); err != nil {
		_ = db.Close()
		return nil, err
	}
	return &Store{db: db, root: db}, nil
}

func delimiter(dsn string) string {
	if strings.Contains(dsn, "?") {
		return "&"
	}
	return "?"
}

// Close 关闭底层数据库连接。
func (s *Store) Close() error {
	if s.root == nil {
		return nil
	}
	return s.root.Close()
}

// Ping 检查数据库连通性，用于健康检查。
func (s *Store) Ping(ctx context.Context) error {
	if s.root != nil {
		return s.root.PingContext(ctx)
	}
	var one int
	return s.db.QueryRowContext(ctx, "SELECT 1").Scan(&one)
}

// WithinTx 在单个事务内执行函数，事务内仓储满足 Repository 接口。
func (s *Store) WithinTx(ctx context.Context, fn func(Repository) error) error {
	if s.root == nil {
		return errors.New("不支持嵌套事务")
	}
	tx, err := s.root.BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		return fmt.Errorf("开启事务失败: %w", err)
	}
	txStore := &Store{db: tx}
	if err := fn(txStore); err != nil {
		if rbErr := tx.Rollback(); rbErr != nil {
			return errors.Join(err, fmt.Errorf("回滚事务失败: %w", rbErr))
		}
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("提交事务失败: %w", err)
	}
	return nil
}

// translateConstraint 将数据库唯一约束冲突翻译为领域冲突错误。
func translateConstraint(err error, resource, id string) error {
	if err == nil {
		return nil
	}
	lower := strings.ToLower(err.Error())
	if strings.Contains(lower, "unique constraint") || strings.Contains(lower, "primary key") {
		return &domain.ConflictError{Resource: resource, ID: id}
	}
	return fmt.Errorf("持久化操作失败: %w", err)
}

func encodeTime(value time.Time) string { return value.UTC().Format(time.RFC3339Nano) }

func nullableTime(value *time.Time) any {
	if value == nil {
		return nil
	}
	return encodeTime(*value)
}

func parseTime(value string) (time.Time, error) {
	parsed, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return time.Time{}, fmt.Errorf("解析存储时间 %q 失败: %w", value, err)
	}
	return parsed.UTC(), nil
}

func parseNullableTime(value sql.NullString) (*time.Time, error) {
	if !value.Valid {
		return nil, nil
	}
	parsed, err := parseTime(value.String)
	if err != nil {
		return nil, err
	}
	return &parsed, nil
}
