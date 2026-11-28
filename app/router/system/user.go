package system

import (
	hsystem "thirteen-admin/app/handlers/system"
	"thirteen-admin/app/router"

	"github.com/gin-gonic/gin"
)

func init() {
	router.RegisterCheckRole(registerUserRouter)
}

func registerUserRouter(g *gin.RouterGroup) {
	h := hsystem.UserHandler{}
	r := g.Group("/system/user")
	{
		r.GET("/list", router.Perm("system:user:list"), h.List)
		r.GET("/profile", h.Profile)
		r.GET("/deptTree", router.Perm("system:user:list"), h.DeptTree)
		r.GET("/authRole/:userId", router.Perm("system:user:query"), h.AuthRole)
		r.GET("", router.Perm("system:user:query"), h.Get)
		r.GET("/:userId", router.Perm("system:user:query"), h.Get)
		r.POST("", router.Perm("system:user:add"), h.Add)
		r.POST("/export", router.Perm("system:user:export"), h.Export)
		r.POST("/importData", router.Perm("system:user:import"), h.ImportData)
		r.POST("/importTemplate", router.Perm("system:user:import"), h.ImportTemplate)
		r.POST("/profile/avatar", h.Avatar)
		r.PUT("", router.Perm("system:user:edit"), h.Edit)
		r.PUT("/resetPwd", router.Perm("system:user:resetPwd"), h.ResetPwd)
		r.PUT("/changeStatus", router.Perm("system:user:edit"), h.ChangeStatus)
		r.PUT("/profile", h.UpdateProfile)
		r.PUT("/profile/updatePwd", h.UpdatePwd)
		r.PUT("/authRole", router.Perm("system:user:edit"), h.SaveAuthRole)
		r.DELETE("/:userId", router.Perm("system:user:remove"), h.Delete)
	}
}
