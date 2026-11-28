package system

import (
	hsystem "thirteen-admin/app/handlers/system"
	"thirteen-admin/app/router"

	"github.com/gin-gonic/gin"
)

func init() {
	router.RegisterCheckRole(registerMenuRouter)
}

func registerMenuRouter(g *gin.RouterGroup) {
	h := hsystem.MenuHandler{}
	r := g.Group("/system/menu")
	{
		r.GET("/list", router.Perm("system:menu:list"), h.List)
		r.GET("/treeselect", router.Perm("system:menu:list", "system:role:edit"), h.TreeSelect)
		r.GET("/roleMenuTreeselect/:roleId", router.Perm("system:menu:list", "system:role:edit"), h.RoleMenuTreeSelect)
		r.GET("/:menuId", router.Perm("system:menu:query"), h.Get)
		r.POST("", router.Perm("system:menu:add"), h.Add)
		r.PUT("", router.Perm("system:menu:edit"), h.Edit)
		r.PUT("/updateSort", router.Perm("system:menu:edit"), h.UpdateSort)
		r.DELETE("/:menuId", router.Perm("system:menu:remove"), h.Delete)
	}
}
