package service

import (
	"testing"
	"time"

	"gridpermit/internal/constants"
)

func TestU64(t *testing.T) {
	if u64(0) != "0" || u64(123) != "123" {
		t.Error("u64 mismatch")
	}
}

func TestCertificationSubmissionAuthorizationAndDates(t *testing.T) {
	svc := &OperatorCertificationService{}
	now := time.Now()
	future := now.Add(24 * time.Hour)
	if _, err := svc.Submit(4, constants.RoleWorker, 3, "高压电工作业证", "CERT-1", "调度中心", &now, &future, ""); err == nil {
		t.Fatal("worker should not submit a certification for another user")
	}
	past := now.Add(-time.Hour)
	if _, err := svc.Submit(4, constants.RoleWorker, 4, "高压电工作业证", "CERT-2", "调度中心", &now, &past, ""); err == nil {
		t.Fatal("expired certification should be rejected before persistence")
	}
}

func TestContains(t *testing.T) {
	if !contains(constants.UserRoleValues, constants.RoleInspector) {
		t.Error("inspector should be in roles")
	}
	if contains(constants.UserRoleValues, "bogus") {
		t.Error("bogus should not be in roles")
	}
}

func TestExecutionCategories(t *testing.T) {
	found := false
	for _, c := range constants.ExecutionCategories {
		if c == "坠落" {
			found = true
		}
	}
	if !found {
		t.Error("坠落 should be in categories")
	}
}

func TestPlanTransitionPolicy(t *testing.T) {
	allowed := [][2]string{
		{constants.PlanDraft, constants.PlanReview},
		{constants.PlanReview, constants.PlanApproved},
		{constants.PlanReview, constants.PlanAborted},
		{constants.PlanApproved, constants.PlanExecuting},
		{constants.PlanExecuting, constants.PlanCompleted},
		{constants.PlanExecuting, constants.PlanAborted},
	}
	for _, transition := range allowed {
		if !canPlanTransition(transition[0], transition[1]) {
			t.Fatalf("expected transition %s -> %s", transition[0], transition[1])
		}
	}
	for _, transition := range [][2]string{
		{constants.PlanDraft, constants.PlanApproved},
		{constants.PlanReview, constants.PlanExecuting},
		{constants.PlanCompleted, constants.PlanDraft},
		{constants.PlanAborted, constants.PlanReview},
	} {
		if canPlanTransition(transition[0], transition[1]) {
			t.Fatalf("forbidden transition accepted: %s -> %s", transition[0], transition[1])
		}
	}
}

func TestStepTransitionPolicy(t *testing.T) {
	if !canStepTransition(constants.StepBlocked, constants.StepReady) ||
		!canStepTransition(constants.StepReady, constants.StepAcknowledged) ||
		!canStepTransition(constants.StepReady, constants.StepFailed) {
		t.Fatal("required step transition rejected")
	}
	if canStepTransition(constants.StepBlocked, constants.StepAcknowledged) ||
		canStepTransition(constants.StepAcknowledged, constants.StepReady) {
		t.Fatal("forbidden step transition accepted")
	}
}
