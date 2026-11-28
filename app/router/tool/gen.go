package tool

import (
	htool "thirteen-admin/app/handlers/tool"
	"thirteen-admin/app/router"
	"thirteen-admin/internal/config"

	"github.com/gin-gonic/gin"
)

func init() {
	router.RegisterCheckRole(registerGenRouter)
}

func registerGenRouter(g *gin.RouterGroup) {
	if !config.GetApplication().Features.CodeGenEnabled {
		return
	}
	h := htool.GenHandler{}
	r := g.Group("/tool/gen")
	{
		r.GET("/list", router.Perm("tool:gen:list"), h.List)
		r.GET("/db/list", router.Perm("tool:gen:list"), h.DbList)
		r.GET("/preview/:tableId", router.Perm("tool:gen:preview"), h.Preview)
		r.GET("/genCode/:tableName", router.Perm("tool:gen:code"), h.GenCode)
		r.GET("/synchDb/:tableName", router.Perm("tool:gen:edit"), h.SynchDb)
		r.GET("/batchGenCode", router.Perm("tool:gen:code"), h.BatchGenCode)
		r.POST("/importTable", router.Perm("tool:gen:import"), h.ImportTable)
		r.POST("/createTable", router.Admin(), h.CreateTable)
		r.PUT("", router.Perm("tool:gen:edit"), h.Update)
		r.DELETE("/:tableId", router.Perm("tool:gen:remove"), h.Delete)
		r.GET("/:tableId", router.Perm("tool:gen:query"), h.Get)
	}
}
