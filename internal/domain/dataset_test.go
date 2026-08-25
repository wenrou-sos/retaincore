package domain

import (
	"testing"
	"time"
)

var baseTime = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

func TestNewDatasetValidation(t *testing.T) {
	_, err := NewDataset("cust-orders-2023", "客户订单", "customer", ClassificationInternal, "数据团队", baseTime)
	if err != nil {
		t.Fatalf("合法数据集被拒绝: %v", err)
	}
	if _, err := NewDataset("Bad ID", "x", "customer", ClassificationInternal, "o", baseTime); err == nil {
		t.Fatal("非法 ID 应被拒绝")
	}
	if _, err := NewDataset("ok", "", "customer", ClassificationInternal, "o", baseTime); err == nil {
		t.Fatal("空名称应被拒绝")
	}
	if _, err := NewDataset("ok", "x", "customer", Classification("top-secret"), "o", baseTime); err == nil {
		t.Fatal("非法敏感级别应被拒绝")
	}
}

func TestDatasetLifecycle(t *testing.T) {
	dataset, _ := NewDataset("cust-1", "订单", "customer", ClassificationConfidential, "owner", baseTime)
	if err := dataset.Archive(); err != nil {
		t.Fatalf("归档失败: %v", err)
	}
	if dataset.Status != DatasetStatusArchived {
		t.Fatalf("状态应为 archived，实际 %s", dataset.Status)
	}
	if err := dataset.Restore(); err != nil {
		t.Fatalf("恢复失败: %v", err)
	}
	if err := dataset.MarkPurged(); err != nil {
		t.Fatalf("清除失败: %v", err)
	}
	if dataset.Status != DatasetStatusPurged {
		t.Fatalf("状态应为 purged，实际 %s", dataset.Status)
	}
	if err := dataset.Restore(); err == nil {
		t.Fatal("已清除数据集不应能恢复")
	}
}
