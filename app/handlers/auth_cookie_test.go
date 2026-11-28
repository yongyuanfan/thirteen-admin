package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestSetRefreshCookieIsHttpOnly(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest("POST", "/login", nil)

	setRefreshCookie(c, "refresh-token", 3600)

	cookie := recorder.Header().Get("Set-Cookie")
	for _, want := range []string{"thirteen_refresh=refresh-token", "HttpOnly", "SameSite=Strict", "Path=/", "Max-Age=3600"} {
		if !strings.Contains(cookie, want) {
			t.Fatalf("cookie %q missing %q", cookie, want)
		}
	}
}

func TestRefreshTokenFromRequestFallsBackToCookie(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("POST", "/refresh", nil)
	c.Request.AddCookie(&http.Cookie{Name: refreshCookieName, Value: "from-cookie"})

	if got := refreshTokenFromRequest(c); got != "from-cookie" {
		t.Fatalf("expected cookie token, got %q", got)
	}
}

func TestRefreshTokenFromRequestIgnoresBody(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("POST", "/refresh", strings.NewReader(`{"refreshToken":"from-body"}`))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Request.AddCookie(&http.Cookie{Name: refreshCookieName, Value: "from-cookie"})
	if got := refreshTokenFromRequest(c); got != "from-cookie" {
		t.Fatalf("body token must be ignored, got %q", got)
	}
}
