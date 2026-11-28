package monitor

import (
	hmonitor "thirteen-admin/app/handlers/monitor"
	"thirteen-admin/app/router"

	"github.com/gin-gonic/gin"
)

func init() {
	router.RegisterCheckRole(registerLogininforRouter)
}

func registerLogininforRouter(g *gin.RouterGroup) {
	h := hmonitor.LogininforHandler{}
	r := g.Group("/monitor/logininfor")
	{
		r.GET("/list", router.Perm("monitor:logininfor:list"), h.List)
		r.GET("/unlock/:userName", router.Perm("monitor:logininfor:unlock"), h.Unlock)
		r.DELETE("/clean", router.Perm("monitor:logininfor:remove"), h.Clean)
		r.POST("/export", router.Perm("monitor:logininfor:export"), h.Export)
		r.DELETE("/:infoId", router.Perm("monitor:logininfor:remove"), h.Delete)
	}
}
