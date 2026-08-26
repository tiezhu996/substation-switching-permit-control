package middleware

import (
	"errors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gridpermit/internal/config"
	"gridpermit/internal/constants"
	"gridpermit/internal/model"
	"gridpermit/internal/util"
	"net/http"
	"strings"
)

const (
	ctxUserID = "user_id"
	ctxPhone  = "phone"
	ctxRole   = "role"
)

// AuthRequired 验证 JWT，将用户信息注入 gin.Context。
func AuthRequired(cfg *config.Config, db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := strings.TrimSpace(c.GetHeader("Authorization"))
		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": constants.CodeUnauthorized, "message": constants.MsgUnauthorized, "data": nil})
			return
		}
		claims, err := util.ParseToken(cfg.JWTSecret, strings.TrimSpace(parts[1]))
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": constants.CodeUnauthorized, "message": constants.MsgUnauthorized, "data": nil})
			return
		}
		var user model.User
		if err := db.First(&user, claims.UserID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": constants.CodeUnauthorized, "message": "账号已停用或登录状态已撤销", "data": nil})
				return
			}
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"code": constants.CodeInternalError, "message": "暂时无法校验登录状态", "data": nil})
			return
		}
		if !user.Active {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": constants.CodeUnauthorized, "message": "账号已停用或登录状态已撤销", "data": nil})
			return
		}
		c.Set(ctxUserID, user.ID)
		c.Set(ctxPhone, user.Phone)
		c.Set(ctxRole, user.Role)
		c.Next()
	}
}

// JWTConfig 将 JWT 配置注入上下文。
func JWTConfig(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("jwt_secret", cfg.JWTSecret)
		c.Set("jwt_expire_hours", cfg.JWTExpireHours)
		c.Next()
	}
}

// GetUserID 从上下文取用户 ID。
func GetUserID(c *gin.Context) uint64 {
	v, _ := c.Get(ctxUserID)
	id, _ := v.(uint64)
	return id
}

// GetPhone 从上下文取手机号。
func GetPhone(c *gin.Context) string {
	v, _ := c.Get(ctxPhone)
	s, _ := v.(string)
	return s
}

// GetRole 从上下文取角色。
func GetRole(c *gin.Context) string {
	v, _ := c.Get(ctxRole)
	s, _ := v.(string)
	return s
}

// RequireRole 基于用户角色校验权限。
func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role := GetRole(c)
		for _, r := range roles {
			if role == r {
				c.Next()
				return
			}
		}
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"code": constants.CodeForbidden, "message": constants.MsgForbidden, "data": nil})
	}
}
