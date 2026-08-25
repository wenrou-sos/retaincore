package domain

import "time"

// AuditAction 枚举所有会被写入审计轨迹的动作，便于检索与统计。
type AuditAction string

const (
	AuditActionDatasetCreated      AuditAction = "dataset.created"
	AuditActionDatasetArchived     AuditAction = "dataset.archived"
	AuditActionDatasetRestored     AuditAction = "dataset.restored"
	AuditActionDatasetPurged       AuditAction = "dataset.purged"
	AuditActionPolicyCreated       AuditAction = "policy.created"
	AuditActionPolicyActivated     AuditAction = "policy.activated"
	AuditActionPolicyRetired       AuditAction = "policy.retired"
	AuditActionBindingCreated      AuditAction = "binding.created"
	AuditActionHoldCreated         AuditAction = "hold.created"
	AuditActionHoldReleased        AuditAction = "hold.released"
	AuditActionExceptionCreated    AuditAction = "exception.created"
	AuditActionExceptionApproved   AuditAction = "exception.approved"
	AuditActionExceptionRejected   AuditAction = "exception.rejected"
	AuditActionExceptionRevoked    AuditAction = "exception.revoked"
	AuditActionEvaluationTriggered AuditAction = "evaluation.triggered"
	AuditActionPurgeJobCreated     AuditAction = "purge_job.created"
	AuditActionPurgeJobApproved    AuditAction = "purge_job.approved"
	AuditActionPurgeJobCancelled   AuditAction = "purge_job.cancelled"
	AuditActionPurgeJobStarted     AuditAction = "purge_job.started"
	AuditActionPurgeJobCompleted   AuditAction = "purge_job.completed"
	AuditActionPurgeJobFailed      AuditAction = "purge_job.failed"
)

// AuditRecord 是一条只追加、不可变的治理审计记录。
type AuditRecord struct {
	ID         string         `json:"id"`
	OccurredAt time.Time      `json:"occurred_at"`
	Actor      string         `json:"actor"`
	Action     AuditAction    `json:"action"`
	EntityType string         `json:"entity_type"`
	EntityID   string         `json:"entity_id"`
	Details    map[string]any `json:"details"`
}

// NewAuditRecord 构造审计记录，occurredAt 由调用方注入以保证时间可测试。
func NewAuditRecord(id string, occurredAt time.Time, actor string, action AuditAction, entityType, entityID string, details map[string]any) AuditRecord {
	if details == nil {
		details = map[string]any{}
	}
	return AuditRecord{
		ID:         id,
		OccurredAt: occurredAt,
		Actor:      actor,
		Action:     action,
		EntityType: entityType,
		EntityID:   entityID,
		Details:    details,
	}
}
