package handlers

import (
	"net/http"
	"strings"

	"thirteen-admin/app/runtime"

	"github.com/gin-gonic/gin"
)

// ServeProfile GET /profile/*filepath
// 仅已登录会话可以读取上传文件。浏览器图片请求会携带 HttpOnly refresh cookie。
func ServeProfile(c *gin.Context) {
	files := runtime.File()
	if files == nil {
		c.Status(http.StatusNotFound)
		return
	}
	rel := strings.TrimPrefix(c.Param("filepath"), "/")
	if rel == "" {
		c.Status(http.StatusNotFound)
		return
	}
	abs, err := files.Resolve(rel)
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}
	c.File(abs)
}
