package router

import (
	"gridpermit/internal/constants"
	"gridpermit/internal/middleware"

	"github.com/gin-gonic/gin"
)

// registerSubstationRoutes 变电站管理路由。
func (r *Router) registerSubstationRoutes(g *gin.RouterGroup) {
	substations := g.Group("/substations")
	substations.Use(middleware.AuthRequired(r.cfg, r.db))
	substations.GET("", r.substation.List)
	substations.GET("/:id", r.substation.Get)
	substations.POST("", middleware.RequireRole(constants.RoleAdmin, constants.RoleSafetyManager), r.substation.Create)
}
