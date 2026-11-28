package monitor

import (
	hmonitor "thirteen-admin/app/handlers/monitor"
	"thirteen-admin/app/router"

	"github.com/gin-gonic/gin"
)

func init() {
	router.RegisterCheckRole(registerOperLogRouter)
}

func registerOperLogRouter(g *gin.RouterGroup) {
	h := hmonitor.OperLogHandler{}
	r := g.Group("/monitor/operlog")
	{
		r.GET("/list", router.Perm("monitor:operlog:list"), h.List)
		r.DELETE("/clean", router.Perm("monitor:operlog:remove"), h.Clean)
		r.POST("/export", router.Perm("monitor:operlog:export"), h.Export)
		r.DELETE("/:operId", router.Perm("monitor:operlog:remove"), h.Delete)
	}
}
