package service

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"retaincore/internal/clock"
	"retaincore/internal/domain"
	"retaincore/internal/store"
)

var errAcceptanceAuditWrite = errors.New("audit write failed")

type acceptanceAuditFailingRepository struct {
	store.Repository
}

func (acceptanceAuditFailingRepository) AppendAudit(context.Context, domain.AuditRecord) error {
	return errAcceptanceAuditWrite
}

type acceptanceTransactor struct {
	repo store.Repository
}

func (t acceptanceTransactor) WithinTx(ctx context.Context, fn func(store.Repository) error) error {
	return fn(t.repo)
}

func TestMutationReportsAuditFailure(t *testing.T) {
	repo, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "acceptance.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = repo.Close() })

	failing := acceptanceAuditFailingRepository{Repository: repo}
	services := New(Dependencies{
		Repository:       repo,
		Transactor:       acceptanceTransactor{repo: failing},
		Clock:            clock.FixedClock{Instant: time.Date(2026, 8, 25, 0, 0, 0, 0, time.UTC)},
		Purger:           LocalPurger{},
		MaxAttempts:      3,
		PurgeTimeout:     time.Second,
		Workers:          1,
		EvaluateInterval: time.Second,
		ExecuteInterval:  time.Second,
	})

	_, err = services.Datasets.Create(context.Background(), "audit-failure", "Audit failure", "compliance", domain.ClassificationInternal, "governance")
	if !errors.Is(err, errAcceptanceAuditWrite) {
		t.Fatalf("expected audit write failure, got %v", err)
	}
}
