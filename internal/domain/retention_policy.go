package domain

import (
	"encoding/json"
	"time"
)

// PurgeMethod 表示清除数据的执行方式。
type PurgeMethod string

const (
	PurgeMethodDelete           PurgeMethod = "delete"
	PurgeMethodAnonymize        PurgeMethod = "anonymize"
	PurgeMethodExportThenDelete PurgeMethod = "export_then_delete"
)

// Valid 判断清除方式是否为合法枚举。
func (m PurgeMethod) Valid() bool {
	switch m {
	case PurgeMethodDelete, PurgeMethodAnonymize, PurgeMethodExportThenDelete:
		return true
	default:
		return false
	}
}

// PolicyStatus 表示保留策略的生命周期状态。
type PolicyStatus string

const (
	PolicyStatusDraft   PolicyStatus = "draft"
	PolicyStatusActive  PolicyStatus = "active"
	PolicyStatusRetired PolicyStatus = "retired"
)

// RetentionPolicy 定义一类数据应保留多久、到期后如何清除。
type RetentionPolicy struct {
	ID                string
	Name              string
	Description       string
	RetentionDuration time.Duration
	PurgeMethod       PurgeMethod
	RequiresApproval  bool
	ReviewDays        int
	Status            PolicyStatus
	Version           int
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// NewRetentionPolicy 校验并构造一条草稿策略，版本从 1 开始。
func NewRetentionPolicy(id, name, description string, duration time.Duration, method PurgeMethod, requiresApproval bool, reviewDays int, now time.Time) (*RetentionPolicy, error) {
	if id == "" {
		return nil, NewValidationError("id", "策略标识符不能为空")
	}
	if name == "" {
		return nil, NewValidationError("name", "策略名称不能为空")
	}
	if duration <= 0 {
		return nil, NewValidationError("retention_duration", "保留时长必须大于 0")
	}
	if !method.Valid() {
		return nil, NewValidationError("purge_method", "清除方式非法")
	}
	if reviewDays < 0 {
		return nil, NewValidationError("review_days", "复核天数不能为负数")
	}
	return &RetentionPolicy{
		ID:                id,
		Name:              name,
		Description:       description,
		RetentionDuration: duration,
		PurgeMethod:       method,
		RequiresApproval:  requiresApproval,
		ReviewDays:        reviewDays,
		Status:            PolicyStatusDraft,
		Version:           1,
		CreatedAt:         now,
		UpdatedAt:         now,
	}, nil
}

// Activate 激活草稿策略。只有草稿可以被激活。
func (p *RetentionPolicy) Activate(now time.Time) error {
	if p.Status != PolicyStatusDraft {
		return &InvalidTransitionError{Entity: "保留策略", From: string(p.Status), To: string(PolicyStatusActive)}
	}
	p.Status = PolicyStatusActive
	p.UpdatedAt = now
	return nil
}

// Retire 退役策略，退役为终态。
func (p *RetentionPolicy) Retire(now time.Time) error {
	if p.Status != PolicyStatusActive {
		return &InvalidTransitionError{Entity: "保留策略", From: string(p.Status), To: string(PolicyStatusRetired)}
	}
	p.Status = PolicyStatusRetired
	p.UpdatedAt = now
	return nil
}

// MarshalJSON 以可读字符串输出保留时长，避免暴露纳秒整数。
func (p RetentionPolicy) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		ID                string       `json:"id"`
		Name              string       `json:"name"`
		Description       string       `json:"description"`
		RetentionDuration string       `json:"retention_duration"`
		PurgeMethod       PurgeMethod  `json:"purge_method"`
		RequiresApproval  bool         `json:"requires_approval"`
		ReviewDays        int          `json:"review_days"`
		Status            PolicyStatus `json:"status"`
		Version           int          `json:"version"`
		CreatedAt         time.Time    `json:"created_at"`
		UpdatedAt         time.Time    `json:"updated_at"`
	}{
		ID:                p.ID,
		Name:              p.Name,
		Description:       p.Description,
		RetentionDuration: FormatRetentionDuration(p.RetentionDuration),
		PurgeMethod:       p.PurgeMethod,
		RequiresApproval:  p.RequiresApproval,
		ReviewDays:        p.ReviewDays,
		Status:            p.Status,
		Version:           p.Version,
		CreatedAt:         p.CreatedAt,
		UpdatedAt:         p.UpdatedAt,
	})
}
