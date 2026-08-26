package domain

import (
	"testing"
	"time"
)

func TestLegalHoldLifecycle(t *testing.T) {
	hold, err := NewLegalHold("h-1", "诉讼保留", "调查中", []string{"cust-1"}, nil, baseTime)
	if err != nil {
		t.Fatalf("构造冻结失败: %v", err)
	}
	if !hold.Covers("cust-1") || hold.Covers("other") {
		t.Fatal("Covers 判断错误")
	}
	if !hold.IsActiveAt(baseTime.Add(time.Hour)) {
		t.Fatal("无过期时间的冻结应持续生效")
	}
	if err := hold.Release(baseTime.Add(time.Hour)); err != nil {
		t.Fatalf("释放失败: %v", err)
	}
	if hold.IsActiveAt(baseTime.Add(2 * time.Hour)) {
		t.Fatal("已释放冻结不应再生效")
	}
}

func TestLegalHoldExpiry(t *testing.T) {
	expiry := baseTime.Add(24 * time.Hour)
	hold, _ := NewLegalHold("h-1", "短期冻结", "临时", []string{"cust-1"}, &expiry, baseTime)
	if !hold.IsActiveAt(baseTime.Add(time.Hour)) {
		t.Fatal("过期前应生效")
	}
	if hold.IsActiveAt(expiry) {
		t.Fatal("到达过期时间后不应生效")
	}
}
