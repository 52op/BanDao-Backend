package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// AdminRequired 要求 admin 角色
// 由 Next.js 代理注入 X-User-Role header
func AdminRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		role := c.GetHeader("X-User-Role")
		if role != "admin" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"code":    403,
				"message": "需要管理员权限",
			})
			return
		}
		c.Next()
	}
}
