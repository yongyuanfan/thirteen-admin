package router

import (
	"context"
	"net/http"
	"time"

	"thirteen-admin/app/middlewares"
	"thirteen-admin/internal/storage"

	"github.com/gin-gonic/gin"
)

var (
	routerNoCheckRole = make([]func(*gin.RouterGroup), 0)
	routerCheckRole   = make([]func(*gin.RouterGroup), 0)
)

// RegisterNoCheckRole 注册无需认证的路由。
func RegisterNoCheckRole(fn func(*gin.RouterGroup)) {
	routerNoCheckRole = append(routerNoCheckRole, fn)
}

// RegisterCheckRole 注册需要认证的路由。
func RegisterCheckRole(fn func(*gin.RouterGroup)) {
	routerCheckRole = append(routerCheckRole, fn)
}

// Perm 为单条路由声明所需权限（任一满足即可）。
func Perm(perms ...string) gin.HandlerFunc {
	return middlewares.RequirePerm(perms...)
}

// Admin 仅允许超级管理员访问。
func Admin() gin.HandlerFunc {
	return middlewares.RequireAdmin()
}

// InitRouter 初始化路由。
func InitRouter(engine *gin.Engine) {
	registerBaseRouter(engine)

	free := engine.Group("")
	for _, f := range routerNoCheckRole {
		f(free)
	}

	authed := engine.Group("", middlewares.Auth())
	for _, f := range routerCheckRole {
		f(authed)
	}
}

func registerBaseRouter(engine *gin.Engine) {
	engine.GET("/ping", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"code": 200,
			"msg":  "pong",
		})
	})
	engine.GET("/healthz", func(ctx *gin.Context) {
		db := storage.GetDB()
		if db == nil {
			ctx.JSON(http.StatusServiceUnavailable, gin.H{"status": "db_not_initialized"})
			return
		}
		sqlDB, err := db.DB()
		if err != nil {
			ctx.JSON(http.StatusServiceUnavailable, gin.H{"status": "db_unavailable"})
			return
		}
		pingCtx, cancel := context.WithTimeout(ctx.Request.Context(), 2*time.Second)
		defer cancel()
		if err := sqlDB.PingContext(pingCtx); err != nil {
			ctx.JSON(http.StatusServiceUnavailable, gin.H{"status": "db_unreachable"})
			return
		}
		if cache := storage.GetCache(); cache != nil {
			if err := cache.Ping(pingCtx); err != nil {
				ctx.JSON(http.StatusServiceUnavailable, gin.H{"status": "cache_unreachable"})
				return
			}
		}
		ctx.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
}
