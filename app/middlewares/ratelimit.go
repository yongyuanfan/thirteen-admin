package middlewares

import (
	"time"

	"thirteen-admin/app/runtime"
	"thirteen-admin/internal/base/handler"

	"github.com/gin-gonic/gin"
)

// RateLimit 按客户端 IP 限制接口频率。缓存不可用时拒绝请求，避免限流被静默跳过。
func RateLimit(name string, limit int64, window time.Duration) gin.HandlerFunc {
	h := &handler.Handler{}
	return func(c *gin.Context) {
		if limit <= 0 || window <= 0 {
			c.Next()
			return
		}
		cache := runtime.Cache()
		if cache == nil {
			h.InternalErrorMsg(c, "系统内部错误")
			c.Abort()
			return
		}
		key := "ratelimit:" + name + ":" + c.ClientIP()
		count, err := cache.Add(c.Request.Context(), key, 1, window)
		if err != nil {
			h.InternalError(c, err)
			c.Abort()
			return
		}
		if count > limit {
			h.Fail(c, handler.CodeTooMany, "请求过于频繁，请稍后再试")
			c.Abort()
			return
		}
		c.Next()
	}
}
