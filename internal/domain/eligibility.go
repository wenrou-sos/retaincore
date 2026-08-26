package domain

import "time"

// EligibilityResult 描述一次保留资格评估的结果。
type EligibilityResult struct {
	Eligible bool      `json:"eligible"`
	Deadline time.Time `json:"deadline"`
	Reason   string    `json:"reason"`
}

// EvaluateEligibility 计算数据集是否达到可清除时点。
//
// 规则：
//  1. 数据集必须是 active 或 archived（purged 不再参与）。
//  2. 若存在 approved 例外，则用例外时长覆盖默认保留时长。
//  3. 截止时间 = last_modified_at + 保留时长 + 复核宽限。
//  4. 当前时间未到截止时间（到达截止时刻即视为已到），或数据集被生效冻结覆盖时，均判定为不可清除。
func EvaluateEligibility(dataset Dataset, policy RetentionPolicy, exception *Exception, now time.Time, held bool) EligibilityResult {
	result := EligibilityResult{Eligible: false}

	if dataset.Status == DatasetStatusPurged {
		result.Reason = "数据集已清除，无需再次评估"
		return result
	}
	if dataset.Status != DatasetStatusActive && dataset.Status != DatasetStatusArchived {
		result.Reason = "数据集状态不支持清除"
		return result
	}
	if policy.Status != PolicyStatusActive {
		result.Reason = "绑定策略未生效"
		return result
	}

	duration := policy.RetentionDuration
	if exception != nil && exception.Status == ExceptionApproved {
		duration = exception.RetentionDuration
	}
	review := time.Duration(policy.ReviewDays) * 24 * time.Hour
	deadline := dataset.LastModifiedAt.Add(duration).Add(review)
	result.Deadline = deadline

	if held {
		result.Reason = "数据集处于保留冻结中"
		return result
	}
	if now.Before(deadline) {
		result.Reason = "尚未达到保留截止时间"
		return result
	}

	result.Eligible = true
	return result
}
