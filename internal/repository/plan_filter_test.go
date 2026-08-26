package repository

import (
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"gridpermit/internal/constants"
	"gridpermit/internal/model"
)

func TestListStatusFilterExact(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.SwitchingPlan{}); err != nil {
		t.Fatal(err)
	}
	db.Create(&model.SwitchingPlan{ID: 1, SubstationID: 1, Version: 1, RiskLevel: "low", CreatedBy: 1, Name: "draft", PlanType: constants.PlanRoutine, Area: "a", PlanDate: time.Now(), InspectorID: 1, Status: constants.PlanDraft})
	db.Create(&model.SwitchingPlan{ID: 2, SubstationID: 1, Version: 1, RiskLevel: "low", CreatedBy: 1, Name: "review", PlanType: constants.PlanRoutine, Area: "a", PlanDate: time.Now(), InspectorID: 1, Status: constants.PlanReview})
	r := NewSwitchingPlanRepository(db)
	list, _, err := r.List(1, 20, constants.PlanReview)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range list {
		if p.Status != constants.PlanReview {
			t.Fatalf("status filter leaked %s plan %d", p.Status, p.ID)
		}
	}
	if len(list) != 1 || list[0].ID != 2 {
		t.Fatalf("want exactly plan 2 in review filter, got %d rows", len(list))
	}
}
