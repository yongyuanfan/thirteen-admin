package middlewares

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"thirteen-admin/app/models"
	"thirteen-admin/app/runtime"
	"thirteen-admin/app/services"
	"thirteen-admin/internal/base/handler"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const maxOperLogBody = 2048

var sensitiveKeys = map[string]struct{}{
	"password":        {},
	"oldpassword":     {},
	"newpassword":     {},
	"confirmpassword": {},
	"token":           {},
	"accesstoken":     {},
	"refreshtoken":    {},
	"secret":          {},
	"authorization":   {},
	"code":            {},
}

var sensitivePairPattern = regexp.MustCompile(`(?i)("?(?:password|oldPassword|newPassword|confirmPassword|token|accessToken|refreshToken|secret|authorization)"?\s*[:=]\s*)("[^"]*"|[^&\s,}]+)`)

// OperLog 记录写操作日志，敏感字段脱敏且不读取大请求体。
func OperLog() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		method := ctx.Request.Method
		if method == http.MethodGet || method == http.MethodOptions || method == http.MethodHead {
			ctx.Next()
			return
		}
		path := ctx.Request.URL.Path
		if isOperLogSkippedPath(path) {
			ctx.Next()
			return
		}
		var body []byte
		contentType := ctx.GetHeader("Content-Type")
		if ctx.Request.Body != nil && !strings.HasPrefix(strings.ToLower(contentType), "multipart/form-data") {
			// 只预读有限前缀，再把完整 body 还原给业务 handler，避免大请求打爆内存。
			prefix, _ := io.ReadAll(io.LimitReader(ctx.Request.Body, maxOperLogBody))
			body = prefix
			ctx.Request.Body = io.NopCloser(io.MultiReader(bytes.NewReader(prefix), ctx.Request.Body))
		}
		start := time.Now()
		ctx.Next()
		cost := time.Since(start).Milliseconds()

		db := dbFromContext(ctx)
		if db == nil {
			return
		}

		status := 0
		if ctx.Writer.Status() >= 400 {
			status = 1
		}
		now := time.Now()
		_ = db.Create(&models.OperLog{
			Title:         path,
			BusinessType:  mapBusinessType(method),
			Method:        path,
			RequestMethod: method,
			OperatorType:  1,
			OperName:      services.ContextUserName(ctx),
			OperURL:       path,
			OperIP:        ctx.ClientIP(),
			OperParam:     sanitizeOperParam(body),
			Status:        status,
			OperTime:      &now,
			CostTime:      cost,
		}).Error
	}
}

func isOperLogSkippedPath(path string) bool {
	switch path {
	case "/login", "/register", "/refresh", "/logout", "/unlockscreen",
		"/system/user/resetPwd", "/system/user/profile/updatePwd",
		"/system/user/profile", "/system/user/profile/avatar",
		"/common/upload", "/common/download", "/common/download/resource":
		return true
	}
	return false
}

func sanitizeOperParam(body []byte) string {
	if len(body) == 0 {
		return ""
	}
	if len(body) > maxOperLogBody {
		body = body[:maxOperLogBody]
	}
	var payload any
	if err := json.Unmarshal(body, &payload); err == nil {
		payload = redactValue(payload)
		if encoded, err := json.Marshal(payload); err == nil {
			return truncateLogString(string(encoded))
		}
	}
	return truncateLogString(sensitivePairPattern.ReplaceAllString(string(body), `$1"***"`))
}

func redactValue(value any) any {
	switch v := value.(type) {
	case map[string]any:
		for key, item := range v {
			if _, sensitive := sensitiveKeys[strings.ToLower(key)]; sensitive {
				v[key] = "***"
				continue
			}
			v[key] = redactValue(item)
		}
		return v
	case []any:
		for i := range v {
			v[i] = redactValue(v[i])
		}
		return v
	default:
		return value
	}
}

func truncateLogString(value string) string {
	const maxLen = 2000
	if len(value) <= maxLen {
		return value
	}
	return value[:maxLen]
}

func dbFromContext(ctx *gin.Context) *gorm.DB {
	if v, ok := ctx.Get(handler.ContextDBKey); ok {
		if db, ok := v.(*gorm.DB); ok && db != nil {
			return db
		}
	}
	return runtime.DB()
}

func mapBusinessType(method string) int {
	switch method {
	case http.MethodPost:
		return 1
	case http.MethodPut:
		return 2
	case http.MethodDelete:
		return 3
	default:
		return 0
	}
}
