package handler

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"gridpermit/internal/model"
)

func newAuditHandler(t *testing.T) *AuditLogHandler {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.AuditLog{}); err != nil {
		t.Fatal(err)
	}
	return NewAuditLogHandler(db, slog.Default())
}

func TestAuditListAbortsOnCanceledContext(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newAuditHandler(t)
	r := gin.New()
	r.GET("/audit", h.List)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req := httptest.NewRequest(http.MethodGet, "/audit", nil).WithContext(ctx)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("canceled ctx returned %d, want 500", w.Code)
	}
}
