package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"gridpermit/internal/config"
	"gridpermit/internal/constants"
	"gridpermit/internal/model"
	"gridpermit/internal/util"
)

func TestAuthAbortsOnCanceledContext(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, _ := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	db.AutoMigrate(&model.User{})
	db.Create(&model.User{ID: 1, Phone: "13800000001", PasswordHash: "x", Name: "a", Role: constants.RoleWorker, Active: true})
	cfg := &config.Config{JWTSecret: "a-very-long-secret-key-for-testing-ok", JWTExpireHours: 1}
	token, err := util.GenerateToken(cfg.JWTSecret, time.Hour, 1, "13800000001", constants.RoleWorker)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req := httptest.NewRequest(http.MethodGet, "/", nil).WithContext(ctx)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r := gin.New()
	r.Use(AuthRequired(cfg, db))
	r.GET("/", func(c *gin.Context) { c.Status(http.StatusNoContent) })
	r.ServeHTTP(w, req)
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("canceled ctx returned %d, want 503", w.Code)
	}
}

func TestAuditRespectsCanceledContext(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, _ := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	db.AutoMigrate(&model.AuditLog{})
	r := gin.New()
	r.Use(func(c *gin.Context) { c.Set("user_id", uint64(1)); c.Set("phone", "x"); c.Next() })
	r.Use(AuditLog(db, slog.Default()))
	r.POST("/x", func(c *gin.Context) { c.Status(http.StatusNoContent) })
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req := httptest.NewRequest(http.MethodPost, "/x", nil).WithContext(ctx)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	var n int64
	db.Model(&model.AuditLog{}).Count(&n)
	if n != 0 {
		t.Fatalf("audit written despite canceled ctx: %d", n)
	}
}
