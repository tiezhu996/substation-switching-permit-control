package router

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"gridpermit/internal/config"
	"gridpermit/internal/handler"
	"gridpermit/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// Router 路由装配器。
type Router struct {
	cfg          *config.Config
	db           *gorm.DB
	redis        *redis.Client
	logger       *slog.Logger
	limiter      *middleware.RateLimiter
	loginLimiter *middleware.RateLimiter

	user       *handler.UserHandler
	execution  *handler.ExecutionAckHandler
	plan       *handler.SwitchingPlanHandler
	item       *handler.PermitStepHandler
	substation *handler.SubstationHandler
	cert       *handler.OperatorCertificationHandler
	dashboard  *handler.DashboardHandler
	upload     *handler.UploadHandler
	auditLog   *handler.AuditLogHandler
}

// New 构造路由装配器。
func New(cfg *config.Config, db *gorm.DB, redisClient *redis.Client, logger *slog.Logger,
	user *handler.UserHandler, execution *handler.ExecutionAckHandler,
	plan *handler.SwitchingPlanHandler, item *handler.PermitStepHandler,
	substation *handler.SubstationHandler, cert *handler.OperatorCertificationHandler,
	dashboard *handler.DashboardHandler, upload *handler.UploadHandler, auditLog *handler.AuditLogHandler) *Router {
	return &Router{
		cfg: cfg, db: db, redis: redisClient, logger: logger,
		limiter:      middleware.NewRateLimiter(redisClient, "api", cfg.RateLimitPerMinute, time.Minute, false),
		loginLimiter: middleware.NewRateLimiter(redisClient, "login", cfg.LoginAttemptLimit, time.Duration(cfg.LoginWindowSeconds)*time.Second, true),
		user:         user, execution: execution, plan: plan, item: item,
		substation: substation, cert: cert, dashboard: dashboard, upload: upload, auditLog: auditLog,
	}
}

// Setup 装配全部路由并返回引擎。
func (r *Router) Setup() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	engine := gin.New()
	if err := engine.SetTrustedProxies(r.cfg.TrustedProxies); err != nil {
		panic("invalid trusted proxy configuration: " + err.Error())
	}
	engine.Use(gin.Recovery())
	engine.Use(middleware.RequestID())
	engine.Use(middleware.RequestLogger(r.logger))
	engine.Use(middleware.ErrorHandler(r.logger))
	engine.Use(middleware.CORS(r.cfg))
	engine.Use(middleware.JWTConfig(r.cfg))
	engine.Use(middleware.AuditLog(r.db, r.logger))

	engine.GET("/healthz", r.health)
	engine.GET("/api/healthz", r.health)
	engine.GET("/api/v1/healthz", r.health)
	engine.Static("/uploads", r.cfg.UploadDir)

	v1 := engine.Group("/api/v1")
	v1.Use(r.limiter.Limit())
	r.registerAuthRoutes(v1)
	r.registerUserRoutes(v1)
	r.registerExecutionRoutes(v1)
	r.registerPlanRoutes(v1)
	r.registerItemRoutes(v1)
	r.registerSubstationRoutes(v1)
	r.registerCertRoutes(v1)
	r.registerDashboardRoutes(v1)
	r.registerUploadRoutes(v1)
	r.registerAuditLogRoutes(v1)
	return engine
}

// registerAuthRoutes 登录注册（限流）。
func (r *Router) registerAuthRoutes(g *gin.RouterGroup) {
	auth := g.Group("/auth")
	auth.POST("/register", r.user.Register)
	auth.POST("/login", r.loginLimiter.Limit(), r.user.Login)
}

// registerUploadRoutes 图片上传。
func (r *Router) registerUploadRoutes(g *gin.RouterGroup) {
	upload := g.Group("/upload")
	upload.Use(middleware.AuthRequired(r.cfg, r.db))
	upload.POST("/image", r.upload.UploadImage)
}

func (r *Router) health(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()
	checks := gin.H{"database": "ok", "redis": "ok"}
	status := http.StatusOK
	sqlDB, err := r.db.DB()
	if err != nil || sqlDB.PingContext(ctx) != nil {
		checks["database"] = "unavailable"
		status = http.StatusServiceUnavailable
	}
	if err := r.redis.Ping(ctx).Err(); err != nil {
		checks["redis"] = "unavailable"
		status = http.StatusServiceUnavailable
	}
	health := "ok"
	if status != http.StatusOK {
		health = "degraded"
	}
	c.JSON(status, gin.H{"status": health, "checks": checks, "time": time.Now().UTC()})
}
