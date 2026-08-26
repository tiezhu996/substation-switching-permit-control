package service

import (
	"log/slog"
	"testing"

	"github.com/glebarez/sqlite"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"gridpermit/internal/model"
	"gridpermit/internal/repository"
)

func newUserService(t *testing.T) *UserService {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.User{}); err != nil {
		t.Fatal(err)
	}
	return NewUserService(repository.NewUserRepository(db), slog.Default())
}

func TestLoginWrongPasswordReturnsError(t *testing.T) {
	svc := newUserService(t)
	hash, _ := bcrypt.GenerateFromPassword([]byte("secret123"), bcrypt.DefaultCost)
	if err := svc.repo.Create(&model.User{Phone: "13800000001", PasswordHash: string(hash), Name: "a", Role: "worker", Active: true}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.Login("a-very-long-secret-key-for-testing-ok", 1, "13800000001", "wrong-password"); err == nil {
		t.Fatal("wrong password should return error")
	}
}

func TestRegisterDuplicateReturnsError(t *testing.T) {
	svc := newUserService(t)
	if _, err := svc.Register("13800000002", "secret123", "a"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Register("13800000002", "secret123", "b"); err == nil {
		t.Fatal("duplicate phone should return error")
	}
}
