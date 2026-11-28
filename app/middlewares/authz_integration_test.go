package middlewares

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"thirteen-admin/app/models"
	"thirteen-admin/app/runtime"
	"thirteen-admin/app/services"
	"thirteen-admin/internal/config"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type authzFixture struct {
	db           *gorm.DB
	admin        string
	low          string
	viewer       string
	adminID      uint
	lowID        uint
	viewerID     uint
	adminRoleID  uint
	lowRoleID    uint
	listMenuID   uint
	removeMenuID uint
}

func setupAuthzFixture(t *testing.T) authzFixture {
	t.Helper()
	dsn := "file:" + strings.ReplaceAll(t.Name(), "/", "_") + "?mode=memory&cache=shared"
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqlDB.Close() })
	if err := db.AutoMigrate(&models.Dept{}, &models.User{}, &models.Role{}, &models.Menu{}, &models.UserRole{}, &models.RoleMenu{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	deptA := models.Dept{DeptName: "A", Status: "0", DelFlag: "0"}
	deptB := models.Dept{DeptName: "B", Status: "0", DelFlag: "0"}
	if err := db.Create(&deptA).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&deptB).Error; err != nil {
		t.Fatal(err)
	}

	adminRole := models.Role{RoleName: "admin", RoleKey: "admin", RoleSort: 1, DataScope: "1", Status: "0", DelFlag: "0"}
	lowRole := models.Role{RoleName: "common", RoleKey: "common", RoleSort: 2, DataScope: "3", Status: "0", DelFlag: "0"}
	if err := db.Create(&adminRole).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&lowRole).Error; err != nil {
		t.Fatal(err)
	}

	listMenu := models.Menu{MenuName: "list", MenuType: "F", Status: "0", Perms: "system:user:list"}
	removeMenu := models.Menu{MenuName: "remove", MenuType: "F", Status: "0", Perms: "system:user:remove"}
	if err := db.Create(&listMenu).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&removeMenu).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&models.RoleMenu{RoleID: lowRole.ID, MenuID: listMenu.ID}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&models.RoleMenu{RoleID: adminRole.ID, MenuID: removeMenu.ID}).Error; err != nil {
		t.Fatal(err)
	}

	now := time.Now()
	adminDept, lowDept, otherDept := deptA.ID, deptA.ID, deptB.ID
	admin := models.User{UserName: "admin", NickName: "admin", Status: "0", DelFlag: "0", DeptID: &adminDept, PwdUpdateDate: &now}
	low := models.User{UserName: "low", NickName: "low", Status: "0", DelFlag: "0", DeptID: &lowDept, PwdUpdateDate: &now}
	viewer := models.User{UserName: "viewer", NickName: "viewer", Status: "0", DelFlag: "0", DeptID: &otherDept, PwdUpdateDate: &now}
	for _, user := range []*models.User{&admin, &low, &viewer} {
		if err := db.Create(user).Error; err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Create(&models.UserRole{UserID: admin.ID, RoleID: adminRole.ID}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&models.UserRole{UserID: low.ID, RoleID: lowRole.ID}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&models.UserRole{UserID: viewer.ID, RoleID: lowRole.ID}).Error; err != nil {
		t.Fatal(err)
	}

	jwt := services.NewJWTManager(config.JWT{Secret: strings.Repeat("x", 32), ExpiresIn: 1800, RefreshExpiresIn: 3600})
	runtime.SetDB(db)
	runtime.SetJWT(jwt)
	runtime.SetOnline(services.NewOnlineService(nil, time.Hour))

	issue := func(userID uint, userName string) string {
		pair, err := jwt.IssuePair(userID, userName, "", time.Time{})
		if err != nil {
			t.Fatal(err)
		}
		return pair.AccessToken
	}
	return authzFixture{
		db: db, admin: issue(admin.ID, admin.UserName), low: issue(low.ID, low.UserName), viewer: issue(viewer.ID, viewer.UserName),
		adminID: admin.ID, lowID: low.ID, viewerID: viewer.ID,
		adminRoleID: adminRole.ID, lowRoleID: lowRole.ID,
		listMenuID: listMenu.ID, removeMenuID: removeMenu.ID,
	}
}

func buildAuthzRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(WithDB())
	authed := r.Group("", Auth())
	ok := func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"code": 200}) }
	authed.GET("/need-list", RequirePerm("system:user:list"), ok)
	authed.GET("/need-remove", RequirePerm("system:user:remove"), ok)
	authed.GET("/getInfo", ok)
	return r
}

func requestCode(t *testing.T, r *gin.Engine, token, path string) int {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	var body struct {
		Code int `json:"code"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode %s: %v (%s)", path, err, rec.Body.String())
	}
	return body.Code
}

func TestRequirePermAndAccountState(t *testing.T) {
	f := setupAuthzFixture(t)
	r := buildAuthzRouter()

	if code := requestCode(t, r, f.admin, "/need-remove"); code != 200 {
		t.Fatalf("admin should pass, got %d", code)
	}
	if code := requestCode(t, r, f.low, "/need-list"); code != 200 {
		t.Fatalf("low user with list perm should pass, got %d", code)
	}
	if code := requestCode(t, r, f.low, "/need-remove"); code != 403 {
		t.Fatalf("low user without remove perm should be forbidden, got %d", code)
	}
	if code := requestCode(t, r, "", "/need-list"); code != 401 {
		t.Fatalf("missing token should be unauthorized, got %d", code)
	}

	// 停用账号：即使 token 未过期也必须拒绝。
	if err := f.db.Model(&models.User{}).Where("user_name = ?", "low").Update("status", "1").Error; err != nil {
		t.Fatal(err)
	}
	if code := requestCode(t, r, f.low, "/need-list"); code != 401 {
		t.Fatalf("disabled user should be unauthorized, got %d", code)
	}
}

func TestInitialPasswordGate(t *testing.T) {
	f := setupAuthzFixture(t)
	r := buildAuthzRouter()
	if err := f.db.Model(&models.User{}).Where("user_name = ?", "low").Update("pwd_update_date", nil).Error; err != nil {
		t.Fatal(err)
	}
	if code := requestCode(t, r, f.low, "/need-list"); code != 601 {
		t.Fatalf("expected 601 before password change, got %d", code)
	}
	if code := requestCode(t, r, f.low, "/getInfo"); code != 200 {
		t.Fatalf("getInfo should be allowed before password change, got %d", code)
	}
}
