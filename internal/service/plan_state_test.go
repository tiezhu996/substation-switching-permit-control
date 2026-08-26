package service

import (
	"log/slog"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"gridpermit/internal/constants"
	"gridpermit/internal/model"
	"gridpermit/internal/repository"
)

func TestPlanIllegalTransitionRejected(t *testing.T) {
	if canPlanTransition(constants.PlanDraft, constants.PlanExecuting) {
		t.Fatal("draft -> executing must be rejected")
	}
}

func TestStepIllegalTransitionRejected(t *testing.T) {
	if canStepTransition(constants.StepAcknowledged, constants.StepReady) {
		t.Fatal("acknowledged -> ready must be rejected")
	}
}

func newTestPlanService(t *testing.T) *SwitchingPlanService {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.SwitchingPlan{}, &model.PermitStep{}, &model.Substation{}, &model.OperatorCertification{}); err != nil {
		t.Fatal(err)
	}
	return NewSwitchingPlanService(db, repository.NewSwitchingPlanRepository(db), repository.NewPermitStepRepository(db), repository.NewUserRepository(db), slog.Default())
}

func TestReviewRejectsSelfReview(t *testing.T) {
	svc := newTestPlanService(t)
	db := svc.db
	db.Create(&model.User{ID: 1, Phone: "13800000001", PasswordHash: "x", Name: "a", Role: constants.RoleWorker, Active: true})
	db.Create(&model.SwitchingPlan{ID: 1, SubstationID: 1, Version: 1, RiskLevel: "low", ReviewerIDs: model.JSONList{}, CreatedBy: 1, SubmittedBy: 1, Name: "p", PlanType: constants.PlanRoutine, Area: "a", PlanDate: time.Now(), InspectorID: 1, Status: constants.PlanReview})
	if _, err := svc.Review(1, 1, constants.PlanApproved, "ok", "req"); err == nil {
		t.Fatal("creator must not review own plan")
	}
}
