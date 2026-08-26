package store

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"retaincore/internal/domain"
)

func TestRetentionBoundariesAreInclusive(t *testing.T) {
	createdAt := time.Date(2026, 4, 8, 10, 30, 0, 0, time.UTC)
	deadline := createdAt.Add(30 * 24 * time.Hour)
	dataset, err := domain.NewDataset("boundary-data", "边界数据", "logs", domain.ClassificationInternal, "governance", createdAt)
	if err != nil {
		t.Fatalf("创建数据集失败: %v", err)
	}
	policy, err := domain.NewRetentionPolicy("p-30d", "30 天", "", 30*24*time.Hour, domain.PurgeMethodDelete, false, 0, createdAt)
	if err != nil {
		t.Fatalf("创建策略失败: %v", err)
	}
	policy.Status = domain.PolicyStatusActive
	result := domain.EvaluateEligibility(*dataset, *policy, nil, deadline, false)
	if !result.Eligible {
		t.Errorf("保留截止时刻应立即具备清除资格，实际原因: %s", result.Reason)
	}

	repo, err := Open(context.Background(), filepath.Join(t.TempDir(), "boundary.db"))
	if err != nil {
		t.Fatalf("打开存储失败: %v", err)
	}
	t.Cleanup(func() { _ = repo.Close() })
	if err := repo.CreateDataset(context.Background(), *dataset); err != nil {
		t.Fatalf("保存数据集失败: %v", err)
	}
	hold, err := domain.NewLegalHold("hold-boundary", "边界冻结", "到期自动解除", []string{dataset.ID}, &deadline, createdAt)
	if err != nil {
		t.Fatalf("创建冻结失败: %v", err)
	}
	if err := repo.CreateHold(context.Background(), *hold); err != nil {
		t.Fatalf("保存冻结失败: %v", err)
	}
	holds, err := repo.ActiveHoldsForDataset(context.Background(), dataset.ID, deadline)
	if err != nil {
		t.Fatalf("查询冻结失败: %v", err)
	}
	if len(holds) != 0 {
		t.Fatalf("冻结到期时刻不应继续生效，实际返回 %d 条", len(holds))
	}
}
