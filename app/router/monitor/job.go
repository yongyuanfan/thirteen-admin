package monitor

import (
	hmonitor "thirteen-admin/app/handlers/monitor"
	"thirteen-admin/app/router"

	"github.com/gin-gonic/gin"
)

func init() {
	router.RegisterCheckRole(registerJobRouter)
	router.RegisterCheckRole(registerJobLogRouter)
}

func registerJobRouter(g *gin.RouterGroup) {
	h := hmonitor.JobHandler{}
	r := g.Group("/monitor/job")
	{
		r.GET("/list", router.Perm("monitor:job:list"), h.List)
		r.PUT("/changeStatus", router.Perm("monitor:job:changeStatus"), h.ChangeStatus)
		r.PUT("/run", router.Perm("monitor:job:changeStatus"), h.Run)
		r.POST("/export", router.Perm("monitor:job:export"), h.Export)
		r.GET("/:jobId", router.Perm("monitor:job:query"), h.Get)
		r.POST("", router.Perm("monitor:job:add"), h.Add)
		r.PUT("", router.Perm("monitor:job:edit"), h.Edit)
		r.DELETE("/:jobId", router.Perm("monitor:job:remove"), h.Delete)
	}
}

func registerJobLogRouter(g *gin.RouterGroup) {
	h := hmonitor.JobLogHandler{}
	r := g.Group("/monitor/jobLog")
	{
		r.GET("/list", router.Perm("monitor:job:list"), h.List)
		r.DELETE("/clean", router.Perm("monitor:job:remove"), h.Clean)
		r.POST("/export", router.Perm("monitor:job:export"), h.Export)
		r.DELETE("/:jobLogId", router.Perm("monitor:job:remove"), h.Delete)
	}
}
