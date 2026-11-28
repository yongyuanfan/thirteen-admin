package system

import (
	hsystem "thirteen-admin/app/handlers/system"
	"thirteen-admin/app/router"

	"github.com/gin-gonic/gin"
)

func init() {
	router.RegisterCheckRole(registerDeptRouter)
}

func registerDeptRouter(g *gin.RouterGroup) {
	h := hsystem.DeptHandler{}
	r := g.Group("/system/dept")
	{
		r.GET("/list", router.Perm("system:dept:list"), h.List)
		r.GET("/list/exclude/:deptId", router.Perm("system:dept:list"), h.ListExclude)
		r.GET("/:deptId", router.Perm("system:dept:query"), h.Get)
		r.POST("", router.Perm("system:dept:add"), h.Add)
		r.PUT("", router.Perm("system:dept:edit"), h.Edit)
		r.PUT("/updateSort", router.Perm("system:dept:edit"), h.UpdateSort)
		r.DELETE("/:deptId", router.Perm("system:dept:remove"), h.Delete)
	}
}
