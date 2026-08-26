package middleware

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func TestRateLimiterFallbackConcurrentSafe(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rl := NewRateLimiter(redis.NewClient(&redis.Options{Addr: "127.0.0.1:1"}), "api", 10000, time.Minute, false)
	r := gin.New()
	r.Use(rl.Limit())
	r.GET("/", func(c *gin.Context) { c.Status(http.StatusNoContent) })
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 64; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)
		}()
	}
	close(start)
	wg.Wait()
}
