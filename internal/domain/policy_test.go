package domain

import (
	"testing"
	"time"
)

func TestRetentionPolicyLifecycle(t *testing.T) {
	policy, err := NewRetentionPolicy("customer-90d", "客户 90 天", "", 90*24*time.Hour, PurgeMethodDelete, true, 0, baseTime)
	if err != nil {
		t.Fatalf("构造策略失败: %v", err)
	}
	if policy.Status != PolicyStatusDraft {
		t.Fatalf("初始状态应为 draft，实际 %s", policy.Status)
	}
	if err := policy.Activate(baseTime.Add(time.Hour)); err != nil {
		t.Fatalf("激活失败: %v", err)
	}
	if err := policy.Activate(baseTime); err == nil {
		t.Fatal("已激活策略不应能重复激活")
	}
	if err := policy.Retire(baseTime.Add(2 * time.Hour)); err != nil {
		t.Fatalf("退役失败: %v", err)
	}
	if err := policy.Retire(baseTime); err == nil {
		t.Fatal("已退役策略不应能重复退役")
	}
}

func TestRetentionPolicyValidation(t *testing.T) {
	if _, err := NewRetentionPolicy("p", "n", "", 0, PurgeMethodDelete, false, 0, baseTime); err == nil {
		t.Fatal("保留时长必须大于 0")
	}
	if _, err := NewRetentionPolicy("p", "n", "", time.Hour, PurgeMethod("explode"), false, 0, baseTime); err == nil {
		t.Fatal("非法清除方式应被拒绝")
	}
	if _, err := NewRetentionPolicy("p", "n", "", time.Hour, PurgeMethodDelete, false, -1, baseTime); err == nil {
		t.Fatal("负数复核天数应被拒绝")
	}
}
