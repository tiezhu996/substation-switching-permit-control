package router

import (
	"gridpermit/internal/middleware"

	"github.com/gin-gonic/gin"
)

// registerItemRoutes 许可步骤路由。
func (r *Router) registerItemRoutes(g *gin.RouterGroup) {
	items := g.Group("/plan-items")
	items.Use(middleware.AuthRequired(r.cfg, r.db))
	items.GET("/by-plan/:id", r.item.ListByPlan)
}
