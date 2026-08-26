package repository

import (
	"errors"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"gridpermit/internal/model"
)

func TestSubstationFindByIDMissingSentinel(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.Substation{}); err != nil {
		t.Fatal(err)
	}
	r := NewSubstationRepository(db)
	if _, err := r.FindByID(999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("FindByID missing want ErrNotFound, got %v", err)
	}
}

func TestSubstationListCountErrorWrapped(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.Substation{}); err != nil {
		t.Fatal(err)
	}
	r := NewSubstationRepository(db)
	sqlDB, _ := db.DB()
	_ = sqlDB.Close()
	if _, _, err := r.List(1, 10, ""); err == nil {
		t.Fatal("want count error")
	} else if errors.Unwrap(err) == nil {
		t.Fatalf("count error should wrap cause, got %v", err)
	}
}

func TestSubstationListFindErrorWrapped(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.Substation{}); err != nil {
		t.Fatal(err)
	}
	insert := `INSERT INTO substations (code, name, topic, participant_ids) VALUES ('C1','n','t','not-json')`
	if err := db.Exec(insert).Error; err != nil {
		t.Fatal(err)
	}
	r := NewSubstationRepository(db)
	if _, _, err := r.List(1, 10, ""); err == nil {
		t.Fatal("want find error")
	} else if errors.Unwrap(err) == nil {
		t.Fatalf("find error should wrap cause, got %v", err)
	}
}
