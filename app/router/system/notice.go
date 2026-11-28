package system

import (
	hsystem "thirteen-admin/app/handlers/system"
	"thirteen-admin/app/router"

	"github.com/gin-gonic/gin"
)

func init() {
	router.RegisterCheckRole(registerNoticeRouter)
}

func registerNoticeRouter(g *gin.RouterGroup) {
	h := hsystem.NoticeHandler{}
	r := g.Group("/system/notice")
	{
		r.GET("/list", router.Perm("system:notice:list"), h.List)
		r.GET("/listTop", h.ListTop)
		r.GET("/readUsers/list", router.Perm("system:notice:query"), h.ReadUsersList)
		r.GET("/:noticeId", h.Get)
		r.POST("", router.Perm("system:notice:add"), h.Add)
		r.POST("/markRead", h.MarkRead)
		r.POST("/markReadAll", h.MarkReadAll)
		r.PUT("", router.Perm("system:notice:edit"), h.Edit)
		r.DELETE("/:noticeId", router.Perm("system:notice:remove"), h.Delete)
	}
}
