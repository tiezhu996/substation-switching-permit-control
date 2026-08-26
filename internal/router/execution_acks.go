package router

import (
	"gridpermit/internal/constants"
	"gridpermit/internal/middleware"

	"github.com/gin-gonic/gin"
)

// registerExecutionRoutes 执行回执路由。
func (r *Router) registerExecutionRoutes(g *gin.RouterGroup) {
	executions := g.Group("/execution")
	executions.Use(middleware.AuthRequired(r.cfg, r.db))
	executions.GET("", r.execution.List)
	executions.GET("/:id", r.execution.Get)
	executions.POST("", middleware.RequireRole(constants.RoleAdmin, constants.RoleSafetyManager, constants.RoleInspector, constants.RoleWorker), r.execution.Report)
}
