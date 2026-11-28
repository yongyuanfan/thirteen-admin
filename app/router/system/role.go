package system

import (
	hsystem "thirteen-admin/app/handlers/system"
	"thirteen-admin/app/router"

	"github.com/gin-gonic/gin"
)

func init() {
	router.RegisterCheckRole(registerRoleRouter)
}

func registerRoleRouter(g *gin.RouterGroup) {
	h := hsystem.RoleHandler{}
	r := g.Group("/system/role")
	{
		r.GET("/list", router.Perm("system:role:list"), h.List)
		r.GET("/authUser/allocatedList", router.Perm("system:role:list"), h.AllocatedList)
		r.GET("/authUser/unallocatedList", router.Perm("system:role:list"), h.UnallocatedList)
		r.GET("/deptTree/:roleId", router.Perm("system:role:list"), h.DeptTree)
		r.GET("/:roleId", router.Perm("system:role:query"), h.Get)
		r.POST("", router.Perm("system:role:add"), h.Add)
		r.POST("/export", router.Perm("system:role:export"), h.Export)
		r.PUT("", router.Perm("system:role:edit"), h.Edit)
		r.PUT("/dataScope", router.Perm("system:role:edit"), h.DataScope)
		r.PUT("/changeStatus", router.Perm("system:role:edit"), h.ChangeStatus)
		r.PUT("/authUser/cancel", router.Perm("system:role:edit"), h.CancelAuthUser)
		r.PUT("/authUser/cancelAll", router.Perm("system:role:edit"), h.CancelAuthUserAll)
		r.PUT("/authUser/selectAll", router.Perm("system:role:edit"), h.SelectAuthUserAll)
		r.DELETE("/:roleId", router.Perm("system:role:remove"), h.Delete)
	}
}
