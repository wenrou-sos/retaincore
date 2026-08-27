package service

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"retaincore/internal/clock"
	"retaincore/internal/domain"
	"retaincore/internal/store"
)

func TestAuditQueryCombinesEntityScope(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 8, 27, 9, 30, 0, 0, time.UTC)
	repo, err := store.Open(ctx, filepath.Join(t.TempDir(), "audit-scope.db"))
	if err != nil {
		t.Fatalf("打开测试存储失败: %v", err)
	}
	t.Cleanup(func() { _ = repo.Close() })

	records := []domain.AuditRecord{
		domain.NewAuditRecord("audit-target", now, "auditor", domain.AuditActionDatasetArchived, "dataset", "shared-id", nil),
		domain.NewAuditRecord("audit-same-id", now.Add(-time.Minute), "auditor", domain.AuditActionPolicyActivated, "policy", "shared-id", nil),
		domain.NewAuditRecord("audit-same-type", now.Add(-2*time.Minute), "auditor", domain.AuditActionDatasetCreated, "dataset", "other-id", nil),
	}
	for _, record := range records {
		if err := repo.AppendAudit(ctx, record); err != nil {
			t.Fatalf("写入审计记录失败: %v", err)
		}
	}

	svc := New(Dependencies{
		Repository: repo,
		Transactor: repo,
		Clock:      clock.FixedClock{Instant: now},
	})
	got, err := svc.Queries.ListAudit(ctx, "dataset", "shared-id", 100, 0)
	if err != nil {
		t.Fatalf("查询复合审计范围失败: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("复合筛选应只返回类型与标识符同时匹配的一条记录，实际返回 %d 条: %#v", len(got), got)
	}
	if got[0].ID != "audit-target" {
		t.Fatalf("复合筛选返回了错误记录: got %q, want %q", got[0].ID, "audit-target")
	}

	byType, err := svc.Queries.ListAudit(ctx, "dataset", "", 100, 0)
	if err != nil {
		t.Fatalf("按实体类型查询失败: %v", err)
	}
	if len(byType) != 2 {
		t.Fatalf("单独按实体类型筛选应保留原语义，实际返回 %d 条", len(byType))
	}

	byID, err := svc.Queries.ListAudit(ctx, "", "shared-id", 100, 0)
	if err != nil {
		t.Fatalf("按实体标识符查询失败: %v", err)
	}
	if len(byID) != 2 {
		t.Fatalf("单独按实体标识符筛选应保留原语义，实际返回 %d 条", len(byID))
	}
}
