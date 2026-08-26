package router

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

func TestHealthRespectsContext(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	r := &Router{db: db, redis: redis.NewClient(&redis.Options{Addr: "127.0.0.1:1"})}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	engine := gin.New()
	engine.GET("/healthz", r.health)
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil).WithContext(ctx)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	var body struct {
		Checks map[string]string `json:"checks"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Checks["database"] != "unavailable" {
		t.Fatalf("database check should be unavailable with canceled ctx, got %v", body.Checks)
	}
}
