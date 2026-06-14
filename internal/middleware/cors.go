package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// CORS 返回可配置的 CORS 中间件
func CORS(allowedOrigins []string) gin.HandlerFunc {
	originSet := make(map[string]struct{}, len(allowedOrigins))
	allowAll := len(allowedOrigins) == 0

	for _, o := range allowedOrigins {
		originSet[o] = struct{}{}
	}

	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")

		if allowAll {
			c.Header("Access-Control-Allow-Origin", "*")
		} else if origin != "" && isOriginAllowed(origin, originSet) {
			c.Header("Access-Control-Allow-Origin", origin)
		}

		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type,Authorization,X-Internal-Secret")

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

func isOriginAllowed(origin string, set map[string]struct{}) bool {
	// 精确匹配
	if _, ok := set[origin]; ok {
		return true
	}

	// 通配符子域名匹配 (如 https://*.it0731.cn)
	for pattern := range set {
		if !strings.Contains(pattern, "*") {
			continue
		}
		parts := strings.SplitN(pattern, "://", 2)
		if len(parts) != 2 {
			continue
		}
		proto := parts[0]
		host := parts[1]

		oParts := strings.SplitN(origin, "://", 2)
		if len(oParts) != 2 {
			continue
		}
		oProto := oParts[0]
		oHost := oParts[1]

		if proto != oProto {
			continue
		}

		host = strings.TrimPrefix(host, "*")
		if strings.HasSuffix(oHost, host) {
			return true
		}
	}

	return false
}
