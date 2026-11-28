package middlewares

import (
	"errors"
	"strconv"
	"strings"

	"thirteen-admin/app/runtime"
	"thirteen-admin/app/services"
	"thirteen-admin/internal/base/handler"

	"github.com/gin-gonic/gin"
)

const (
	ContextUserIDKey   = "authUserID"
	ContextUserNameKey = "authUserName"
	ContextTokenKey    = "authToken"
	ContextSidKey      = "authSid"
)

// Auth JWT 鉴权中间件（JWT 从 runtime 读取）。
func Auth() gin.HandlerFunc {
	h := &handler.Handler{}
	return func(ctx *gin.Context) {
		jwtManager := runtime.JWT()
		if jwtManager == nil {
			h.Unauthorized(ctx, "认证失败，无法访问系统资源")
			ctx.Abort()
			return
		}

		header := ctx.GetHeader("Authorization")
		if header == "" {
			h.Unauthorized(ctx, "认证失败，无法访问系统资源")
			ctx.Abort()
			return
		}
		const prefix = "Bearer "
		if !strings.HasPrefix(header, prefix) {
			h.Unauthorized(ctx, "认证失败，无法访问系统资源")
			ctx.Abort()
			return
		}
		tokenStr := strings.TrimSpace(strings.TrimPrefix(header, prefix))
		if tokenStr == "" {
			h.Unauthorized(ctx, "认证失败，无法访问系统资源")
			ctx.Abort()
			return
		}

		claims, err := jwtManager.ParseAccess(tokenStr)
		if err != nil {
			if errors.Is(err, services.ErrExpiredToken) {
				h.Unauthorized(ctx, "登录状态已过期")
			} else {
				h.Unauthorized(ctx, "认证失败，无法访问系统资源")
			}
			ctx.Abort()
			return
		}

		if jwtManager.AutoRevokeToken() {
			online := runtime.Online()
			if online != nil {
				ok, err := online.TokenExists(ctx, claims.Sid)
				if err != nil {
					h.Unauthorized(ctx, "认证失败，无法访问系统资源")
					ctx.Abort()
					return
				}
				if !ok {
					h.Unauthorized(ctx, "登录状态已过期")
					ctx.Abort()
					return
				}
			}
		}

		db := dbFromContext(ctx)
		if db == nil {
			h.InternalErrorMsg(ctx, "系统内部错误")
			ctx.Abort()
			return
		}
		uid, err := strconv.ParseUint(claims.UserID, 10, 64)
		if err != nil {
			h.Unauthorized(ctx, "认证失败，无法访问系统资源")
			ctx.Abort()
			return
		}
		active, passwordChanged, err := services.UserSecurityState(db, uint(uid))
		if err != nil {
			h.InternalError(ctx, err)
			ctx.Abort()
			return
		}
		if !active {
			h.Unauthorized(ctx, "账号已停用或不存在")
			ctx.Abort()
			return
		}
		if !passwordChanged && !isPasswordChangeAllowedPath(ctx.Request.URL.Path) {
			h.Fail(ctx, handler.CodeWarn, "请先修改密码（初始密码未修改或已过期）")
			ctx.Abort()
			return
		}
		if locked, err := services.ScreenLocked(ctx.Request.Context(), runtime.Cache(), claims.Sid); err != nil {
			h.InternalError(ctx, err)
			ctx.Abort()
			return
		} else if locked && !isScreenLockAllowedPath(ctx.Request.URL.Path) {
			h.Fail(ctx, handler.CodeLocked, "屏幕已锁定，请先解锁")
			ctx.Abort()
			return
		}

		ctx.Set(ContextUserIDKey, claims.UserID)
		ctx.Set(ContextUserNameKey, claims.UserName)
		ctx.Set(ContextTokenKey, tokenStr)
		ctx.Set(ContextSidKey, claims.Sid)
		ctx.Next()
	}
}

// isPasswordChangeAllowedPath 未修改初始密码时仍允许访问的接口，避免用户被完全锁死。
func isPasswordChangeAllowedPath(path string) bool {
	switch path {
	case "/getInfo", "/getRouters", "/unlockscreen", "/logout",
		"/system/user/profile", "/system/user/profile/updatePwd":
		return true
	}
	return false
}

func isScreenLockAllowedPath(path string) bool {
	switch path {
	case "/getInfo", "/getRouters", "/unlockscreen", "/logout", "/lockscreen":
		return true
	}
	return false
}

// RequireAdmin 仅允许超级管理员访问。
func RequireAdmin() gin.HandlerFunc {
	h := &handler.Handler{}
	return func(ctx *gin.Context) {
		userID := services.ContextUserID(ctx)
		db := dbFromContext(ctx)
		if userID == 0 || db == nil {
			h.Unauthorized(ctx, "认证失败，无法访问系统资源")
			ctx.Abort()
			return
		}
		admin, err := services.IsAdminUser(db, userID)
		if err != nil {
			h.InternalError(ctx, err)
			ctx.Abort()
			return
		}
		if !admin {
			h.Forbidden(ctx, "仅超级管理员可执行此操作")
			ctx.Abort()
			return
		}
		ctx.Next()
	}
}

// RequirePerm 要求当前用户具备任一给定权限；超级管理员自动放行。
func RequirePerm(required ...string) gin.HandlerFunc {
	h := &handler.Handler{}
	return func(ctx *gin.Context) {
		userID := services.ContextUserID(ctx)
		if userID == 0 {
			h.Unauthorized(ctx, "认证失败，无法访问系统资源")
			ctx.Abort()
			return
		}
		db := dbFromContext(ctx)
		if db == nil {
			h.InternalErrorMsg(ctx, "系统内部错误")
			ctx.Abort()
			return
		}
		allowed, err := services.HasAnyPermission(db, userID, required...)
		if err != nil {
			h.InternalError(ctx, err)
			ctx.Abort()
			return
		}
		if !allowed {
			h.Forbidden(ctx, "没有权限，请联系管理员授权")
			ctx.Abort()
			return
		}
		ctx.Next()
	}
}
