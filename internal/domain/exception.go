package domain

import (
	"encoding/json"
	"time"
)

// ExceptionStatus 表示策略例外的审批状态。
type ExceptionStatus string

const (
	ExceptionPending  ExceptionStatus = "pending"
	ExceptionApproved ExceptionStatus = "approved"
	ExceptionRejected ExceptionStatus = "rejected"
	ExceptionRevoked  ExceptionStatus = "revoked"
)

// Exception 为特定数据集覆盖默认保留时长，需人工审批后生效。
type Exception struct {
	ID                string
	DatasetID         string
	PolicyID          string
	RetentionDuration time.Duration
	Reason            string
	Status            ExceptionStatus
	CreatedAt         time.Time
	ReviewedAt        *time.Time
}

// NewException 校验并构造待审批的策略例外。
func NewException(id, datasetID, policyID string, duration time.Duration, reason string, now time.Time) (*Exception, error) {
	if id == "" {
		return nil, NewValidationError("id", "例外标识符不能为空")
	}
	if datasetID == "" {
		return nil, NewValidationError("dataset_id", "数据集标识符不能为空")
	}
	if policyID == "" {
		return nil, NewValidationError("policy_id", "策略标识符不能为空")
	}
	if duration <= 0 {
		return nil, NewValidationError("retention_duration", "覆盖后的保留时长必须大于 0")
	}
	if reason == "" {
		return nil, NewValidationError("reason", "例外原因不能为空")
	}
	return &Exception{
		ID:                id,
		DatasetID:         datasetID,
		PolicyID:          policyID,
		RetentionDuration: duration,
		Reason:            reason,
		Status:            ExceptionPending,
		CreatedAt:         now,
	}, nil
}

// Approve 批准待审批的例外。
func (e *Exception) Approve(now time.Time) error {
	if e.Status != ExceptionPending {
		return &InvalidTransitionError{Entity: "策略例外", From: string(e.Status), To: string(ExceptionApproved)}
	}
	e.Status = ExceptionApproved
	e.ReviewedAt = &now
	return nil
}

// Reject 驳回待审批的例外。
func (e *Exception) Reject(now time.Time) error {
	if e.Status != ExceptionPending {
		return &InvalidTransitionError{Entity: "策略例外", From: string(e.Status), To: string(ExceptionRejected)}
	}
	e.Status = ExceptionRejected
	e.ReviewedAt = &now
	return nil
}

// Revoke 撤销已批准的例外。
func (e *Exception) Revoke(now time.Time) error {
	if e.Status != ExceptionApproved {
		return &InvalidTransitionError{Entity: "策略例外", From: string(e.Status), To: string(ExceptionRevoked)}
	}
	e.Status = ExceptionRevoked
	e.ReviewedAt = &now
	return nil
}

// MarshalJSON 以可读字符串输出覆盖后的保留时长。
func (e Exception) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		ID                string          `json:"id"`
		DatasetID         string          `json:"dataset_id"`
		PolicyID          string          `json:"policy_id"`
		RetentionDuration string          `json:"retention_duration"`
		Reason            string          `json:"reason"`
		Status            ExceptionStatus `json:"status"`
		CreatedAt         time.Time       `json:"created_at"`
		ReviewedAt        *time.Time      `json:"reviewed_at"`
	}{
		ID:                e.ID,
		DatasetID:         e.DatasetID,
		PolicyID:          e.PolicyID,
		RetentionDuration: FormatRetentionDuration(e.RetentionDuration),
		Reason:            e.Reason,
		Status:            e.Status,
		CreatedAt:         e.CreatedAt,
		ReviewedAt:        e.ReviewedAt,
	})
}
