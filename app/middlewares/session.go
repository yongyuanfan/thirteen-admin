package middlewares

import (
	"strings"

	"thirteen-admin/app/runtime"
	"thirteen-admin/internal/base/handler"

	"github.com/gin-gonic/gin"
)

// SessionPresent 允许 Bearer access token 或 HttpOnly refresh cookie 证明会话。
// 用于浏览器直接请求的资源（如 img），这些请求不会带上内存中的 access token。
func SessionPresent() gin.HandlerFunc {
	h := &handler.Handler{}
	return func(c *gin.Context) {
		jwtManager := runtime.JWT()
		if jwtManager == nil {
			h.Unauthorized(c, "认证失败，无法访问系统资源")
			c.Abort()
			return
		}
		var userID string
		var sid string
		if header := c.GetHeader("Authorization"); strings.HasPrefix(header, "Bearer ") {
			token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
			claims, err := jwtManager.ParseAccess(token)
			if err != nil || claims == nil {
				h.Unauthorized(c, "认证失败，无法访问系统资源")
				c.Abort()
				return
			}
			userID = claims.UserID
			sid = claims.Sid
		} else if token, err := c.Cookie("thirteen_refresh"); err == nil && strings.TrimSpace(token) != "" {
			claims, err := jwtManager.ParseRefresh(strings.TrimSpace(token))
			if err != nil || claims == nil {
				h.Unauthorized(c, "认证失败，无法访问系统资源")
				c.Abort()
				return
			}
			userID = claims.UserID
			sid = claims.Sid
		} else {
			h.Unauthorized(c, "认证失败，无法访问系统资源")
			c.Abort()
			return
		}
		if jwtManager.AutoRevokeToken() {
			online := runtime.Online()
			if online != nil {
				ok, err := online.TokenExists(c.Request.Context(), sid)
				if err != nil || !ok {
					h.Unauthorized(c, "登录状态已过期")
					c.Abort()
					return
				}
			}
		}
		c.Set(ContextUserIDKey, userID)
		c.Set(ContextSidKey, sid)
		c.Next()
	}
}
