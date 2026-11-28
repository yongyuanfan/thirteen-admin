package system

import (
	hsystem "thirteen-admin/app/handlers/system"
	"thirteen-admin/app/router"

	"github.com/gin-gonic/gin"
)

func init() {
	router.RegisterCheckRole(registerConfigRouter)
}

func registerConfigRouter(g *gin.RouterGroup) {
	h := hsystem.ConfigHandler{}
	r := g.Group("/system/config")
	{
		r.GET("/list", router.Perm("system:config:list"), h.List)
		r.GET("/configKey/:configKey", router.Perm("system:config:query"), h.GetByKey)
		r.DELETE("/refreshCache", router.Perm("system:config:edit"), h.RefreshCache)
		r.GET("/:configId", router.Perm("system:config:query"), h.Get)
		r.POST("", router.Perm("system:config:add"), h.Add)
		r.POST("/export", router.Perm("system:config:export"), h.Export)
		r.PUT("", router.Perm("system:config:edit"), h.Edit)
		r.DELETE("/:configId", router.Perm("system:config:remove"), h.Delete)
	}
}
