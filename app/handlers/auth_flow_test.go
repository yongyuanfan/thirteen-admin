package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"thirteen-admin/app/models"
	"thirteen-admin/app/runtime"
	"thirteen-admin/app/services"
	"thirteen-admin/internal/base/handler"
	"thirteen-admin/internal/config"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupAuthFlow(t *testing.T) (*gin.Engine, *gorm.DB) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file:authflow?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqlDB.Close() })
	if err := db.AutoMigrate(&models.User{}, &models.Logininfor{}); err != nil {
		t.Fatal(err)
	}
	hash, _ := bcrypt.GenerateFromPassword([]byte("StrongPass9#"), bcrypt.DefaultCost)
	now := time.Now()
	dept := uint(1)
	if err := db.Create(&models.User{
		UserName: "admin", NickName: "admin", Password: string(hash), Status: "0", DelFlag: "0",
		DeptID: &dept, PwdUpdateDate: &now, CreatedBy: "test",
	}).Error; err != nil {
		t.Fatal(err)
	}

	jwt := services.NewJWTManager(config.JWT{Secret: strings.Repeat("z", 32), ExpiresIn: 1800, RefreshExpiresIn: 3600})
	runtime.SetDB(db)
	runtime.SetJWT(jwt)
	runtime.SetCaptcha(services.NewCaptchaService(nil, false))
	runtime.SetOnline(nil)

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set(handler.ContextDBKey, db.WithContext(c.Request.Context()))
		c.Next()
	})
	h := AuthHandler{}
	r.POST("/login", h.Login)
	r.POST("/refresh", h.Refresh)
	r.POST("/logout", h.Logout)
	return r, db
}

func doJSON(t *testing.T, r *gin.Engine, path, body, cookie string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	if cookie != "" {
		req.Header.Set("Cookie", cookie)
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func cookiePair(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	for _, raw := range rec.Result().Cookies() {
		if raw.Name == refreshCookieName {
			return raw.Name + "=" + raw.Value
		}
	}
	t.Fatalf("refresh cookie not found: %v", rec.Header().Values("Set-Cookie"))
	return ""
}

func TestLoginRefreshLogoutCookieFlow(t *testing.T) {
	r, _ := setupAuthFlow(t)
	login := doJSON(t, r, "/login", `{"username":"admin","password":"StrongPass9#","code":"x","uuid":"y"}`, "")
	if login.Code != http.StatusOK {
		t.Fatalf("login status %d: %s", login.Code, login.Body.String())
	}
	var loginBody map[string]any
	if err := json.Unmarshal(login.Body.Bytes(), &loginBody); err != nil {
		t.Fatal(err)
	}
	if loginBody["code"].(float64) != 200 || loginBody["token"] == nil {
		t.Fatalf("unexpected login body: %s", login.Body.String())
	}
	if _, ok := loginBody["refreshToken"]; ok {
		t.Fatalf("refresh token must not be exposed in body: %s", login.Body.String())
	}
	cookie := cookiePair(t, login)

	refresh := doJSON(t, r, "/refresh", `{}`, cookie)
	if refresh.Code != http.StatusOK {
		t.Fatalf("refresh status %d: %s", refresh.Code, refresh.Body.String())
	}
	var refreshBody map[string]any
	_ = json.Unmarshal(refresh.Body.Bytes(), &refreshBody)
	if refreshBody["token"] == nil {
		t.Fatalf("refresh did not return access token: %s", refresh.Body.String())
	}
	newCookie := cookiePair(t, refresh)

	logout := doJSON(t, r, "/logout", `{}`, newCookie)
	if logout.Code != http.StatusOK {
		t.Fatalf("logout status %d", logout.Code)
	}
	cleared := false
	for _, c := range logout.Result().Cookies() {
		if c.Name == refreshCookieName && c.MaxAge < 0 {
			cleared = true
		}
	}
	if !cleared {
		t.Fatalf("logout did not clear refresh cookie: %v", logout.Header().Values("Set-Cookie"))
	}
}
