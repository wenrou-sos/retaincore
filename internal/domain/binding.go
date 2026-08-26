package domain

import "time"

// PolicyBinding 记录数据集在某个时点绑定到某条策略版本的关联，历史绑定不可删除。
type PolicyBinding struct {
	DatasetID     string    `json:"dataset_id"`
	PolicyID      string    `json:"policy_id"`
	PolicyVersion int       `json:"policy_version"`
	EffectiveAt   time.Time `json:"effective_at"`
	CreatedAt     time.Time `json:"created_at"`
}

// NewPolicyBinding 构造一条策略绑定记录。
func NewPolicyBinding(datasetID, policyID string, policyVersion int, now time.Time) (*PolicyBinding, error) {
	if datasetID == "" || policyID == "" {
		return nil, NewValidationError("id", "数据集与策略标识符不能为空")
	}
	if policyVersion < 1 {
		return nil, NewValidationError("policy_version", "策略版本必须为正整数")
	}
	return &PolicyBinding{
		DatasetID:     datasetID,
		PolicyID:      policyID,
		PolicyVersion: policyVersion,
		EffectiveAt:   now,
		CreatedAt:     now,
	}, nil
}
