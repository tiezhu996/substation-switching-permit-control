package router

import (
	"github.com/gin-gonic/gin"
	"gridpermit/internal/constants"
	"gridpermit/internal/middleware"
)

// registerAuditLogRoutes 审计日志路由（管理员和安全复核人）。
func (r *Router) registerAuditLogRoutes(g *gin.RouterGroup) {
	logs := g.Group("/audit-logs")
	logs.Use(middleware.AuthRequired(r.cfg, r.db), middleware.RequireRole(constants.RoleAdmin, constants.RoleSafetyManager))
	logs.GET("", r.auditLog.List)
}

// registerDashboardRoutes 仪表盘路由。
func (r *Router) registerDashboardRoutes(g *gin.RouterGroup) {
	dash := g.Group("/dashboard")
	dash.Use(middleware.AuthRequired(r.cfg, r.db))
	dash.GET("/stats", r.dashboard.Stats)
}

// registerCertRoutes 人员资质路由。
func (r *Router) registerCertRoutes(g *gin.RouterGroup) {
	certs := g.Group("/certifications")
	certs.Use(middleware.AuthRequired(r.cfg, r.db))
	certs.GET("", middleware.RequireRole(constants.RoleAdmin, constants.RoleSafetyManager), r.cert.List)
	certs.GET("/by-user", r.cert.ListByUser)
	certs.POST("", r.cert.Submit)
	certs.POST("/:id/review", middleware.RequireRole(constants.RoleAdmin, constants.RoleSafetyManager), r.cert.Review)
}

// registerUserRoutes 用户路由。
func (r *Router) registerUserRoutes(g *gin.RouterGroup) {
	users := g.Group("/users")
	users.Use(middleware.AuthRequired(r.cfg, r.db))
	users.GET("/me", r.user.Me)
	users.PUT("/me", r.user.UpdateProfile)
	users.GET("", middleware.RequireRole(constants.RoleAdmin), r.user.List)
}
