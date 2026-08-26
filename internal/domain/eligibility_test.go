package domain

import (
	"testing"
	"time"
)

func TestEvaluateEligibility(t *testing.T) {
	dataset, _ := NewDataset("cust-1", "订单", "customer", ClassificationInternal, "owner", baseTime)
	dataset.LastModifiedAt = baseTime.Add(-100 * 24 * time.Hour)
	policy, _ := NewRetentionPolicy("p", "n", "", 30*24*time.Hour, PurgeMethodDelete, false, 0, baseTime)
	policy.Status = PolicyStatusActive

	now := baseTime
	if result := EvaluateEligibility(*dataset, *policy, nil, now, false); !result.Eligible {
		t.Fatalf("超过保留期应可清除，原因: %s", result.Reason)
	}

	fresh := dataset
	fresh.LastModifiedAt = now
	if result := EvaluateEligibility(*fresh, *policy, nil, now, false); result.Eligible {
		t.Fatal("未到保留期不应可清除")
	}

	if result := EvaluateEligibility(*dataset, *policy, nil, now, true); result.Eligible {
		t.Fatal("处于冻结的数据集不应可清除")
	}
}

func TestEvaluateEligibilityException(t *testing.T) {
	dataset, _ := NewDataset("cust-1", "订单", "customer", ClassificationInternal, "owner", baseTime)
	dataset.LastModifiedAt = baseTime.Add(-100 * 24 * time.Hour)
	policy, _ := NewRetentionPolicy("p", "n", "", 365*24*time.Hour, PurgeMethodDelete, false, 0, baseTime)
	policy.Status = PolicyStatusActive

	exception, _ := NewException("e", "cust-1", "p", 30*24*time.Hour, "合同要求", baseTime)
	exception.Status = ExceptionApproved

	if result := EvaluateEligibility(*dataset, *policy, exception, baseTime, false); !result.Eligible {
		t.Fatalf("已批准例外应覆盖默认时长，原因: %s", result.Reason)
	}
}
