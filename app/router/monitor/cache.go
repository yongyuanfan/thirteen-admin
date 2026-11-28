package monitor

import (
	hmonitor "thirteen-admin/app/handlers/monitor"
	"thirteen-admin/app/router"

	"github.com/gin-gonic/gin"
)

func init() {
	router.RegisterCheckRole(registerCacheRouter)
}

func registerCacheRouter(g *gin.RouterGroup) {
	h := hmonitor.CacheHandler{}
	r := g.Group("/monitor/cache")
	{
		r.GET("", router.Perm("monitor:cache:list"), h.GetInfo)
		r.GET("/getNames", router.Perm("monitor:cache:list"), h.GetNames)
		r.DELETE("/clearCacheAll", router.Admin(), h.ClearCacheAll)
		r.DELETE("/clearCacheName/:cacheName", router.Admin(), h.ClearCacheName)
		r.DELETE("/clearCacheKey/:cacheKey", router.Admin(), h.ClearCacheKey)
		r.GET("/getKeys/:cacheName", router.Perm("monitor:cache:list"), h.GetKeys)
		r.GET("/getValue/:cacheName/*cacheKey", router.Perm("monitor:cache:list"), h.GetValue)
	}
}
