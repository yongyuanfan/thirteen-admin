package router

import (
	"time"

	"thirteen-admin/app/handlers"
	"thirteen-admin/app/middlewares"

	"github.com/gin-gonic/gin"
)

func init() {
	RegisterNoCheckRole(registerAuthNoCheckRole)
	RegisterCheckRole(registerAuthCheckRole)
}

func registerAuthNoCheckRole(g *gin.RouterGroup) {
	h := handlers.AuthHandler{}
	g.POST("/login", middlewares.RateLimit("login", 30, time.Minute), h.Login)
	g.POST("/register", middlewares.RateLimit("register", 10, time.Minute), h.Register)
	g.GET("/captchaImage", middlewares.RateLimit("captcha", 60, time.Minute), h.CaptchaImage)
	g.POST("/refresh", middlewares.RateLimit("refresh", 60, time.Minute), h.Refresh)
	g.POST("/logout", h.Logout)
}

func registerAuthCheckRole(g *gin.RouterGroup) {
	h := handlers.AuthHandler{}
	g.GET("/getInfo", h.GetInfo)
	g.POST("/lockscreen", h.LockScreen)
	g.POST("/unlockscreen", h.UnlockScreen)
	g.GET("/getRouters", h.GetRouters)
}
