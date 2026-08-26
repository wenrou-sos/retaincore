package service

import (
	"context"
	"time"

	"github.com/google/uuid"

	"retaincore/internal/clock"
	"retaincore/internal/domain"
	"retaincore/internal/store"
)

// Transactor 提供事务执行能力，事务内回调收到事务作用域的 Repository。
type Transactor interface {
	WithinTx(context.Context, func(store.Repository) error) error
}

// Purger 抽象数据清除适配器，真实的删除动作由此执行并返回不可伪造的证据摘要。
type Purger interface {
	Purge(ctx context.Context, datasetID string, method domain.PurgeMethod, timeout time.Duration) (evidence string, err error)
}

// Dependencies 汇总服务层所需的外部依赖，由 main 负责装配。
type Dependencies struct {
	Repository       store.Repository
	Transactor       Transactor
	Clock            clock.Clock
	Purger           Purger
	MaxAttempts      int
	PurgeTimeout     time.Duration
	Workers          int
	EvaluateInterval time.Duration
	ExecuteInterval  time.Duration
}

// base 是所有服务共享的内部依赖与通用工具。
type base struct {
	repo          store.Repository
	tx            Transactor
	clock         clock.Clock
	purger        Purger
	maxAttempts   int
	purgeTimeout  time.Duration
	workers       int
	evaluateEvery time.Duration
	executeEvery  time.Duration
}

// audit 在事务内执行一次写操作并追加审计记录，保证业务变更与证据原子提交。
// 审计写入失败时返回错误以触发事务回滚，使调用方获知操作未满足审计要求，
// 同时避免业务写入脱离审计记录单独提交。
func (b *base) audit(ctx context.Context, entityType, entityID string, action domain.AuditAction, details map[string]any, fn func(store.Repository) error) error {
	return b.tx.WithinTx(ctx, func(repo store.Repository) error {
		if err := fn(repo); err != nil {
			return err
		}
		return repo.AppendAudit(ctx, domain.NewAuditRecord(newID(), b.clock.Now(), Actor(ctx), action, entityType, entityID, details))
	})
}

// record 仅追加一条审计记录，无需包装业务写操作。
func (b *base) record(ctx context.Context, entityType, entityID string, action domain.AuditAction, details map[string]any) error {
	return b.repo.AppendAudit(ctx, domain.NewAuditRecord(newID(), b.clock.Now(), Actor(ctx), action, entityType, entityID, details))
}

// newID 生成全局唯一标识符。
func newID() string {
	return uuid.NewString()
}

type actorKey struct{}

// WithActor 将操作者注入上下文，缺省为 system。
func WithActor(ctx context.Context, actor string) context.Context {
	if actor == "" {
		actor = "system"
	}
	return context.WithValue(ctx, actorKey{}, actor)
}

// Actor 从上下文读取操作者。
func Actor(ctx context.Context) string {
	if value, ok := ctx.Value(actorKey{}).(string); ok && value != "" {
		return value
	}
	return "system"
}

// Services 聚合所有业务服务，便于一次性构造与注入。
type Services struct {
	Datasets   *DatasetService
	Policies   *PolicyService
	Holds      *HoldService
	Exceptions *ExceptionService
	PurgeJobs  *PurgeJobService
	Evaluator  *EvaluationService
	Executor   *PurgeExecutor
	Queries    *QueryService
}

// New 装配全部服务。
func New(deps Dependencies) *Services {
	b := &base{
		repo:          deps.Repository,
		tx:            deps.Transactor,
		clock:         deps.Clock,
		purger:        deps.Purger,
		maxAttempts:   deps.MaxAttempts,
		purgeTimeout:  deps.PurgeTimeout,
		workers:       deps.Workers,
		evaluateEvery: deps.EvaluateInterval,
		executeEvery:  deps.ExecuteInterval,
	}
	return &Services{
		Datasets:   &DatasetService{base: b},
		Policies:   &PolicyService{base: b},
		Holds:      &HoldService{base: b},
		Exceptions: &ExceptionService{base: b},
		PurgeJobs:  &PurgeJobService{base: b},
		Evaluator:  &EvaluationService{base: b},
		Executor:   &PurgeExecutor{base: b},
		Queries:    &QueryService{base: b},
	}
}
