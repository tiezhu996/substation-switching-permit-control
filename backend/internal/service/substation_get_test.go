package service

import (
	"errors"
	"log/slog"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"gridpermit/internal/constants"
	"gridpermit/internal/model"
	"gridpermit/internal/repository"
	"gridpermit/internal/util"
)

func TestSubstationFindMissingMapsNotFound(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.Substation{}, &model.User{}); err != nil {
		t.Fatal(err)
	}
	svc := NewSubstationService(repository.NewSubstationRepository(db), repository.NewUserRepository(db), slog.Default())
	if _, err := svc.Get(999); err == nil {
		t.Fatal("want error")
	} else {
		var appErr *util.AppError
		if !errors.As(err, &appErr) || appErr.Code != constants.CodeNotFound {
			t.Fatalf("want not-found AppError, got %v", err)
		}
	}
}
