package system

import (
	hsystem "thirteen-admin/app/handlers/system"
	"thirteen-admin/app/router"

	"github.com/gin-gonic/gin"
)

func init() {
	router.RegisterCheckRole(registerPostRouter)
}

func registerPostRouter(g *gin.RouterGroup) {
	h := hsystem.PostHandler{}
	r := g.Group("/system/post")
	{
		r.GET("/list", router.Perm("system:post:list"), h.List)
		r.GET("/:postId", router.Perm("system:post:query"), h.Get)
		r.POST("", router.Perm("system:post:add"), h.Add)
		r.POST("/export", router.Perm("system:post:export"), h.Export)
		r.PUT("", router.Perm("system:post:edit"), h.Edit)
		r.DELETE("/:postId", router.Perm("system:post:remove"), h.Delete)
	}
}
