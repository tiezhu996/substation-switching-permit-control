package router

import (
	"gridpermit/internal/constants"
	"gridpermit/internal/middleware"

	"github.com/gin-gonic/gin"
)

// registerPlanRoutes 倒闸计划路由。
func (r *Router) registerPlanRoutes(g *gin.RouterGroup) {
	plans := g.Group("/plans")
	plans.Use(middleware.AuthRequired(r.cfg, r.db))
	plans.GET("", r.plan.List)
	plans.GET("/:id", r.plan.Get)
	plans.POST("", middleware.RequireRole(constants.RoleAdmin, constants.RoleSafetyManager, constants.RoleInspector, constants.RoleWorker), r.plan.Create)
	plans.POST("/:id/submit", middleware.RequireRole(constants.RoleAdmin, constants.RoleSafetyManager, constants.RoleInspector, constants.RoleWorker), r.plan.SubmitReview)
	plans.POST("/:id/review", middleware.RequireRole(constants.RoleAdmin, constants.RoleSafetyManager), r.plan.Review)
	plans.POST("/:id/start", middleware.RequireRole(constants.RoleAdmin, constants.RoleSafetyManager, constants.RoleInspector, constants.RoleWorker), r.plan.Start)
	plans.GET("/:id/report", r.plan.Report)
}
