package middlewares

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"thirteen-admin/app/runtime"

	"github.com/gin-gonic/gin"
)

func TestSessionPresentRejectsAnonymousProfileRead(t *testing.T) {
	gin.SetMode(gin.TestMode)
	runtime.SetJWT(nil)
	router := gin.New()
	router.GET("/profile/*filepath", SessionPresent(), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	req := httptest.NewRequest(http.MethodGet, "/profile/upload/a.png", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if !strings.Contains(rec.Body.String(), `"code":401`) {
		t.Fatalf("anonymous profile read must be rejected, body=%s", rec.Body.String())
	}
}

func TestForwardedHTTPSRequiresTrustedProxy(t *testing.T) {
	gin.SetMode(gin.TestMode)
	SetTrustedProxyNets(nil)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	c.Request.Header.Set("X-Forwarded-Proto", "https")
	if RequestIsHTTPS(c) {
		t.Fatal("untrusted peer must not upgrade the request to https")
	}
}
