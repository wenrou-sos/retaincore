package domain

import "time"

// HoldStatus 表示保留冻结的状态。
type HoldStatus string

const (
	HoldStatusActive   HoldStatus = "active"
	HoldStatusReleased HoldStatus = "released"
)

// LegalHold 对一组数据集施加保留冻结，冻结期间禁止清除。
type LegalHold struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Reason     string     `json:"reason"`
	DatasetIDs []string   `json:"dataset_ids"`
	ExpiresAt  *time.Time `json:"expires_at"`
	Status     HoldStatus `json:"status"`
	CreatedAt  time.Time  `json:"created_at"`
	ReleasedAt *time.Time `json:"released_at"`
}

// NewLegalHold 校验并构造保留冻结。
func NewLegalHold(id, name, reason string, datasetIDs []string, expiresAt *time.Time, now time.Time) (*LegalHold, error) {
	if id == "" {
		return nil, NewValidationError("id", "冻结标识符不能为空")
	}
	if name == "" {
		return nil, NewValidationError("name", "冻结名称不能为空")
	}
	if reason == "" {
		return nil, NewValidationError("reason", "冻结原因不能为空")
	}
	if len(datasetIDs) == 0 {
		return nil, NewValidationError("dataset_ids", "冻结至少需要关联一个数据集")
	}
	if expiresAt != nil && !expiresAt.After(now) {
		return nil, NewValidationError("expires_at", "冻结过期时间必须晚于当前时间")
	}
	return &LegalHold{
		ID:         id,
		Name:       name,
		Reason:     reason,
		DatasetIDs: append([]string(nil), datasetIDs...),
		ExpiresAt:  expiresAt,
		Status:     HoldStatusActive,
		CreatedAt:  now,
	}, nil
}

// Covers 判断冻结是否覆盖指定数据集。
func (h *LegalHold) Covers(datasetID string) bool {
	for _, id := range h.DatasetIDs {
		if id == datasetID {
			return true
		}
	}
	return false
}

// IsActiveAt 判断冻结在给定时刻是否仍然生效（考虑过期时间）。
func (h *LegalHold) IsActiveAt(at time.Time) bool {
	if h.Status != HoldStatusActive {
		return false
	}
	if h.ExpiresAt != nil && !at.Before(*h.ExpiresAt) {
		return false
	}
	return true
}

// Release 释放冻结，释放为终态。
func (h *LegalHold) Release(now time.Time) error {
	if h.Status != HoldStatusActive {
		return &InvalidTransitionError{Entity: "保留冻结", From: string(h.Status), To: string(HoldStatusReleased)}
	}
	h.Status = HoldStatusReleased
	h.ReleasedAt = &now
	return nil
}
