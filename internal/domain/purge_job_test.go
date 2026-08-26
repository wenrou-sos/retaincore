package domain

import (
	"testing"
)

func TestPurgeJobStateMachine(t *testing.T) {
	job, err := NewPurgeJob("job-1", "cust-1", "policy-1", 1, 3, "key-1", baseTime)
	if err != nil {
		t.Fatalf("构造任务失败: %v", err)
	}
	path := []PurgeJobState{PurgeJobScheduled, PurgeJobAwaitingApproval, PurgeJobApproved, PurgeJobRunning, PurgeJobFailed, PurgeJobScheduled, PurgeJobRunning, PurgeJobCompleted}
	for _, next := range path {
		if err := job.TransitionTo(next, baseTime); err != nil {
			t.Fatalf("迁移 %s -> %s 失败: %v", job.State, next, err)
		}
	}
	if !job.State.Terminal() {
		t.Fatalf("completed 应为终态")
	}
	if job.CanTransitionTo(PurgeJobRunning) {
		t.Fatal("终态不应再迁移")
	}
}

func TestPurgeJobInvalidTransition(t *testing.T) {
	job, _ := NewPurgeJob("job-1", "cust-1", "policy-1", 1, 3, "key-1", baseTime)
	if err := job.TransitionTo(PurgeJobCompleted, baseTime); err == nil {
		t.Fatal("pending 不应直接迁移到 completed")
	}
}
