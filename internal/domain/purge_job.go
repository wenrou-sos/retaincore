package domain

import "time"

// PurgeJobState 表示清除任务的状态。
type PurgeJobState string

const (
	PurgeJobPending          PurgeJobState = "pending"
	PurgeJobScheduled        PurgeJobState = "scheduled"
	PurgeJobAwaitingApproval PurgeJobState = "awaiting_approval"
	PurgeJobApproved         PurgeJobState = "approved"
	PurgeJobRunning          PurgeJobState = "running"
	PurgeJobCompleted        PurgeJobState = "completed"
	PurgeJobFailed           PurgeJobState = "failed"
	PurgeJobCancelled        PurgeJobState = "cancelled"
)

// Terminal 判断状态是否为终态。
func (s PurgeJobState) Terminal() bool {
	return s == PurgeJobCompleted || s == PurgeJobCancelled
}

// PurgeJob 表示一次针对特定数据集的清除任务，带重试与幂等语义。
type PurgeJob struct {
	ID             string        `json:"id"`
	DatasetID      string        `json:"dataset_id"`
	PolicyID       string        `json:"policy_id"`
	PolicyVersion  int           `json:"policy_version"`
	IdempotencyKey string        `json:"idempotency_key"`
	State          PurgeJobState `json:"state"`
	AttemptCount   int           `json:"attempt_count"`
	MaxAttempts    int           `json:"max_attempts"`
	ScheduledAt    *time.Time    `json:"scheduled_at"`
	ExecutedAt     *time.Time    `json:"executed_at"`
	CompletedAt    *time.Time    `json:"completed_at"`
	EvidenceDigest string        `json:"evidence_digest"`
	LastError      string        `json:"last_error"`
	CreatedAt      time.Time     `json:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at"`
}

// NewPurgeJob 构造一条初始为 pending 的清除任务。
func NewPurgeJob(id, datasetID, policyID string, policyVersion, maxAttempts int, idempotencyKey string, now time.Time) (*PurgeJob, error) {
	if id == "" || datasetID == "" || policyID == "" {
		return nil, NewValidationError("id", "任务、数据集与策略标识符不能为空")
	}
	if policyVersion < 1 {
		return nil, NewValidationError("policy_version", "策略版本必须为正整数")
	}
	if maxAttempts < 1 {
		return nil, NewValidationError("max_attempts", "最大尝试次数必须为正整数")
	}
	if idempotencyKey == "" {
		return nil, NewValidationError("idempotency_key", "幂等键不能为空")
	}
	return &PurgeJob{
		ID:             id,
		DatasetID:      datasetID,
		PolicyID:       policyID,
		PolicyVersion:  policyVersion,
		IdempotencyKey: idempotencyKey,
		State:          PurgeJobPending,
		MaxAttempts:    maxAttempts,
		CreatedAt:      now,
		UpdatedAt:      now,
	}, nil
}

// TransitionTo 依据状态机执行一次状态迁移。
func (j *PurgeJob) TransitionTo(next PurgeJobState, now time.Time) error {
	if !j.CanTransitionTo(next) {
		return &InvalidTransitionError{Entity: "清除任务", From: string(j.State), To: string(next)}
	}
	j.State = next
	j.UpdatedAt = now
	return nil
}

// CanTransitionTo 返回状态机允许的迁移集合。
func (j *PurgeJob) CanTransitionTo(next PurgeJobState) bool {
	switch j.State {
	case PurgeJobPending:
		return next == PurgeJobScheduled
	case PurgeJobScheduled:
		return next == PurgeJobAwaitingApproval || next == PurgeJobRunning || next == PurgeJobCancelled
	case PurgeJobAwaitingApproval:
		return next == PurgeJobApproved || next == PurgeJobCancelled
	case PurgeJobApproved:
		return next == PurgeJobRunning || next == PurgeJobCancelled
	case PurgeJobRunning:
		return next == PurgeJobCompleted || next == PurgeJobFailed
	case PurgeJobFailed:
		return next == PurgeJobScheduled || next == PurgeJobCancelled
	default:
		return false
	}
}
