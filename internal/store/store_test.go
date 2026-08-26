package store

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"retaincore/internal/domain"
)

func openTestStore(t *testing.T) *Store {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	repo, err := Open(context.Background(), path)
	if err != nil {
		t.Fatalf("打开测试存储失败: %v", err)
	}
	t.Cleanup(func() { _ = repo.Close() })
	return repo
}

func TestDatasetCRUD(t *testing.T) {
	repo := openTestStore(t)
	ctx := context.Background()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	dataset, _ := domain.NewDataset("cust-1", "订单", "customer", domain.ClassificationInternal, "owner", now)
	if err := repo.CreateDataset(ctx, *dataset); err != nil {
		t.Fatalf("创建数据集失败: %v", err)
	}
	if err := repo.CreateDataset(ctx, *dataset); err == nil {
		t.Fatal("重复 ID 应报冲突")
	}
	got, err := repo.GetDataset(ctx, "cust-1")
	if err != nil {
		t.Fatalf("读取数据集失败: %v", err)
	}
	if got.Name != "订单" {
		t.Fatalf("名称不匹配: %s", got.Name)
	}
	if err := repo.SetDatasetStatus(ctx, "cust-1", domain.DatasetStatusArchived, now); err != nil {
		t.Fatalf("更新状态失败: %v", err)
	}
}

func TestPolicyBindingAndCurrent(t *testing.T) {
	repo := openTestStore(t)
	ctx := context.Background()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	dataset, _ := domain.NewDataset("cust-1", "订单", "customer", domain.ClassificationInternal, "owner", now)
	if err := repo.CreateDataset(ctx, *dataset); err != nil {
		t.Fatalf("创建数据集失败: %v", err)
	}
	policy, _ := domain.NewRetentionPolicy("p-90d", "客户 90 天", "", 90*24*time.Hour, domain.PurgeMethodDelete, false, 0, now)
	policy.Status = domain.PolicyStatusActive
	if err := repo.CreatePolicy(ctx, *policy); err != nil {
		t.Fatalf("创建策略失败: %v", err)
	}
	binding, _ := domain.NewPolicyBinding("cust-1", "p-90d", 1, now)
	if err := repo.CreateBinding(ctx, *binding); err != nil {
		t.Fatalf("创建绑定失败: %v", err)
	}
	current, err := repo.CurrentPolicyForDataset(ctx, "cust-1")
	if err != nil {
		t.Fatalf("查询当前策略失败: %v", err)
	}
	if current.ID != "p-90d" {
		t.Fatalf("当前策略应为 p-90d，实际 %s", current.ID)
	}
}

func TestPurgeJobClaimAndFail(t *testing.T) {
	repo := openTestStore(t)
	ctx := context.Background()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	dataset, _ := domain.NewDataset("cust-1", "订单", "customer", domain.ClassificationInternal, "owner", now)
	if err := repo.CreateDataset(ctx, *dataset); err != nil {
		t.Fatalf("创建数据集失败: %v", err)
	}
	policy, _ := domain.NewRetentionPolicy("p-90d", "客户 90 天", "", 90*24*time.Hour, domain.PurgeMethodDelete, false, 0, now)
	if err := repo.CreatePolicy(ctx, *policy); err != nil {
		t.Fatalf("创建策略失败: %v", err)
	}
	job, _ := domain.NewPurgeJob("job-1", "cust-1", "p-90d", 1, 3, "key-1", now)
	job.State = domain.PurgeJobScheduled
	if err := repo.CreatePurgeJob(ctx, *job); err != nil {
		t.Fatalf("创建任务失败: %v", err)
	}
	claimed, err := repo.ClaimPurgeJobs(ctx, now, 10)
	if err != nil {
		t.Fatalf("抢占任务失败: %v", err)
	}
	if len(claimed) != 1 || claimed[0].State != domain.PurgeJobRunning {
		t.Fatalf("应抢占到 1 个运行中任务，实际 %d 个", len(claimed))
	}
	retry, err := repo.FailPurgeJob(ctx, "job-1", "模拟失败", now)
	if err != nil {
		t.Fatalf("标记失败出错: %v", err)
	}
	if !retry {
		t.Fatal("尝试次数未超限应返回重试")
	}
}

func TestHoldAndException(t *testing.T) {
	repo := openTestStore(t)
	ctx := context.Background()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	dataset, _ := domain.NewDataset("cust-1", "订单", "customer", domain.ClassificationInternal, "owner", now)
	if err := repo.CreateDataset(ctx, *dataset); err != nil {
		t.Fatalf("创建数据集失败: %v", err)
	}
	policy, _ := domain.NewRetentionPolicy("p-90d", "客户 90 天", "", 90*24*time.Hour, domain.PurgeMethodDelete, false, 0, now)
	if err := repo.CreatePolicy(ctx, *policy); err != nil {
		t.Fatalf("创建策略失败: %v", err)
	}
	hold, _ := domain.NewLegalHold("h-1", "诉讼", "调查", []string{"cust-1"}, nil, now)
	if err := repo.CreateHold(ctx, *hold); err != nil {
		t.Fatalf("创建冻结失败: %v", err)
	}
	active, err := repo.ActiveHoldsForDataset(ctx, "cust-1", now)
	if err != nil || len(active) != 1 {
		t.Fatalf("应存在 1 条活动冻结，实际 %d (err=%v)", len(active), err)
	}

	exception, _ := domain.NewException("e-1", "cust-1", "p-90d", 30*24*time.Hour, "合同", now)
	if err := repo.CreateException(ctx, *exception); err != nil {
		t.Fatalf("创建例外失败: %v", err)
	}
	if err := repo.SetExceptionStatus(ctx, "e-1", domain.ExceptionApproved, now); err != nil {
		t.Fatalf("批准例外失败: %v", err)
	}
	got, err := repo.GetActiveException(ctx, "cust-1")
	if err != nil || got.ID != "e-1" {
		t.Fatalf("应返回已批准例外，实际 %v (err=%v)", got.ID, err)
	}
}

func TestAuditAppendAndList(t *testing.T) {
	repo := openTestStore(t)
	ctx := context.Background()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	record := domain.NewAuditRecord("a-1", now, "tester", domain.AuditActionDatasetCreated, "dataset", "cust-1", map[string]any{"name": "订单"})
	if err := repo.AppendAudit(ctx, record); err != nil {
		t.Fatalf("追加审计失败: %v", err)
	}
	records, err := repo.ListAudit(ctx, AuditFilter{Limit: 10})
	if err != nil || len(records) != 1 {
		t.Fatalf("应返回 1 条审计，实际 %d (err=%v)", len(records), err)
	}
	if records[0].Details["name"] != "订单" {
		t.Fatalf("审计详情不匹配: %v", records[0].Details)
	}
}
