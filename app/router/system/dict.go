package system

import (
	hsystem "thirteen-admin/app/handlers/system"
	"thirteen-admin/app/router"

	"github.com/gin-gonic/gin"
)

func init() {
	router.RegisterCheckRole(registerDictRouter)
}

func registerDictRouter(g *gin.RouterGroup) {
	h := hsystem.DictHandler{}
	typ := g.Group("/system/dict/type")
	{
		typ.GET("/list", router.Perm("system:dict:list"), h.TypeList)
		typ.GET("/optionselect", router.Perm("system:dict:list"), h.TypeOptionSelect)
		typ.DELETE("/refreshCache", router.Perm("system:dict:edit"), h.TypeRefreshCache)
		typ.GET("/:dictId", router.Perm("system:dict:query"), h.TypeGet)
		typ.POST("", router.Perm("system:dict:add"), h.TypeAdd)
		typ.POST("/export", router.Perm("system:dict:export"), h.TypeExport)
		typ.PUT("", router.Perm("system:dict:edit"), h.TypeEdit)
		typ.DELETE("/:dictId", router.Perm("system:dict:remove"), h.TypeDelete)
	}

	data := g.Group("/system/dict/data")
	{
		data.GET("/list", router.Perm("system:dict:list"), h.DataList)
		data.GET("/type/:dictType", h.DataByType)
		data.GET("/:dictCode", router.Perm("system:dict:query"), h.DataGet)
		data.POST("", router.Perm("system:dict:add"), h.DataAdd)
		data.POST("/export", router.Perm("system:dict:export"), h.DataExport)
		data.PUT("", router.Perm("system:dict:edit"), h.DataEdit)
		data.DELETE("/:dictCode", router.Perm("system:dict:remove"), h.DataDelete)
	}
}
