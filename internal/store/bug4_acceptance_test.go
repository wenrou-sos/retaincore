package store

import (
	"context"
	"testing"
	"time"

	"retaincore/internal/domain"
)

func TestListQueriesKeepRowsOpenWhileScanning(t *testing.T) {
	repo := openTestStore(t)
	ctx := context.Background()
	now := time.Date(2026, 8, 26, 4, 0, 0, 0, time.UTC)

	older, err := domain.NewDataset("records-1", "Older retention records", "governance", domain.ClassificationInternal, "compliance", now)
	if err != nil {
		t.Fatalf("create dataset value: %v", err)
	}
	newer, err := domain.NewDataset("records-2", "Newer retention records", "governance", domain.ClassificationInternal, "compliance", now.Add(time.Minute))
	if err != nil {
		t.Fatalf("create second dataset value: %v", err)
	}
	if err := repo.CreateDataset(ctx, *older); err != nil {
		t.Fatalf("persist dataset: %v", err)
	}
	if err := repo.CreateDataset(ctx, *newer); err != nil {
		t.Fatalf("persist second dataset: %v", err)
	}
	olderRecord := domain.NewAuditRecord("audit-1", now, "operator", domain.AuditActionDatasetCreated, "dataset", older.ID, map[string]any{"source": "acceptance"})
	newerRecord := domain.NewAuditRecord("audit-2", now.Add(time.Minute), "operator", domain.AuditActionDatasetCreated, "dataset", newer.ID, map[string]any{"source": "acceptance"})
	if err := repo.AppendAudit(ctx, olderRecord); err != nil {
		t.Fatalf("persist audit record: %v", err)
	}
	if err := repo.AppendAudit(ctx, newerRecord); err != nil {
		t.Fatalf("persist second audit record: %v", err)
	}

	datasets, err := repo.ListDatasets(ctx, DatasetFilter{Category: "governance", Status: domain.DatasetStatusActive, Limit: 1, Offset: 1})
	if err != nil {
		t.Fatalf("list datasets: %v", err)
	}
	if len(datasets) != 1 || datasets[0].ID != older.ID {
		t.Fatalf("list datasets returned %#v, want dataset %q", datasets, older.ID)
	}

	records, err := repo.ListAudit(ctx, AuditFilter{EntityType: "dataset", Limit: 1, Offset: 1})
	if err != nil {
		t.Fatalf("list audit records: %v", err)
	}
	if len(records) != 1 || records[0].ID != olderRecord.ID {
		t.Fatalf("list audit records returned %#v, want record %q", records, olderRecord.ID)
	}

	if _, err := repo.GetDataset(ctx, older.ID); err != nil {
		t.Fatalf("database operation after list queries: %v", err)
	}
}
