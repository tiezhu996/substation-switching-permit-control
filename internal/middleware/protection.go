package middleware

import (
	"context"
	"errors"
	"fmt"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gridpermit/internal/config"
	"gridpermit/internal/constants"
	"gridpermit/internal/util"
	"log/slog"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// CORS 跨域配置，来源从环境变量 APP_CORS_ORIGINS 读取，生产默认不允许 *。
func CORS(cfg *config.Config) gin.HandlerFunc {
	origins := cfg.CORSOrigins
	if len(origins) == 0 {
		origins = []string{"http://localhost:18503"}
	}
	return cors.New(cors.Config{
		AllowOrigins:     origins,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "X-Request-Id"},
		ExposeHeaders:    []string{"X-Request-Id"},
		AllowCredentials: false,
	})
}

// ErrorHandler 统一错误响应格式。
func ErrorHandler(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if len(c.Errors) == 0 {
			return
		}
		err := c.Errors.Last().Err
		var appErr *util.AppError
		if errors.As(err, &appErr) {
			status := appErrorStatus(appErr.Code)
			c.JSON(status, gin.H{"code": appErr.Code, "message": appErr.Message, "data": nil})
			return
		}
		logger.Error("unhandled error", "error", err.Error(), "path", c.FullPath())
		c.JSON(http.StatusInternalServerError, gin.H{"code": constants.CodeInternalError, "message": constants.MsgInternalError, "data": nil})
	}
}

func appErrorStatus(code int) int {
	switch code {
	case constants.CodeUnauthorized, constants.CodeInvalidCredentials:
		return http.StatusUnauthorized
	case constants.CodeForbidden:
		return http.StatusForbidden
	case constants.CodeNotFound:
		return http.StatusNotFound
	case constants.CodeConflict, constants.CodeExecutionStatusConflict:
		return http.StatusConflict
	case constants.CodeValidationFailed:
		return http.StatusUnprocessableEntity
	case constants.CodeTooManyRequests:
		return http.StatusTooManyRequests
	default:
		return http.StatusBadRequest
	}
}

type fallbackCounter struct {
	window int64
	count  int64
}

// fallbackCounters 进程内降级计数窗口，按限流 key 聚合。
// fallbackMu 保护该 map 及其值的并发访问：Redis 故障时所有请求都会落到降级路径，
// 不加锁会出现 map 并发读写 panic 与计数器 data race。
var (
	fallbackMu       sync.Mutex
	fallbackCounters = map[string]*fallbackCounter{}
)

var rateLimitScript = redis.NewScript(`
local current = redis.call('INCR', KEYS[1])
if current == 1 then
  redis.call('PEXPIRE', KEYS[1], ARGV[1])
end
return current
`)

// RateLimiter uses Redis so limits remain consistent across backend replicas.
type RateLimiter struct {
	client     *redis.Client
	prefix     string
	limit      int64
	window     time.Duration
	failClosed bool
}

// NewRateLimiter 构造限流器。
func NewRateLimiter(client *redis.Client, prefix string, limit int, window time.Duration, failClosed bool) *RateLimiter {
	if limit < 1 {
		limit = 120
	}
	if window <= 0 {
		window = time.Minute
	}
	return &RateLimiter{client: client, prefix: prefix, limit: int64(limit), window: window, failClosed: failClosed}
}

// Limit 返回限流中间件。
func (rl *RateLimiter) Limit() gin.HandlerFunc {
	return func(c *gin.Context) {
		key := fmt.Sprintf("rate:%s:%s", rl.prefix, c.ClientIP())
		ctx, cancel := context.WithTimeout(c.Request.Context(), 300*time.Millisecond)
		defer cancel()
		current, err := rateLimitScript.Run(ctx, rl.client, []string{key}, rl.window.Milliseconds()).Int64()
		if err != nil {
			if rl.failClosed {
				c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"code": constants.CodeInternalError, "message": "登录保护服务暂时不可用", "data": nil})
				return
			}
			now := time.Now().Unix()
			fallbackMu.Lock()
			w := fallbackCounters[key]
			if w == nil || w.window != now {
				fallbackCounters[key] = &fallbackCounter{window: now, count: 1}
			} else {
				w.count++
			}
			exceeded := fallbackCounters[key].count > rl.limit
			fallbackMu.Unlock()
			if exceeded {
				c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"code": constants.CodeTooManyRequests, "message": constants.MsgTooManyRequests, "data": nil})
				return
			}
			c.Next()
			return
		}
		remaining := rl.limit - current
		if remaining < 0 {
			remaining = 0
		}
		c.Header("X-RateLimit-Limit", strconv.FormatInt(rl.limit, 10))
		c.Header("X-RateLimit-Remaining", strconv.FormatInt(remaining, 10))
		if current > rl.limit {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"code": constants.CodeTooManyRequests, "message": constants.MsgTooManyRequests, "data": nil})
			return
		}
		c.Next()
	}
}
