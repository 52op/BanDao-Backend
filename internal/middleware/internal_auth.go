package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// InternalAuth 验证 X-Internal-Secret 请求头
// 仅信任来自 Next.js 代理的请求
func InternalAuth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		headerName := "X-Internal-Secret"
		token := c.GetHeader(headerName)
		if token == "" {
			// 也支持 Authorization: Bearer <secret>
			auth := c.GetHeader("Authorization")
			if strings.HasPrefix(auth, "Bearer ") {
				token = strings.TrimPrefix(auth, "Bearer ")
			}
		}

		if token == "" || token != secret {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "未授权：缺少有效的内部密钥",
			})
			return
		}

		c.Next()
	}
}
