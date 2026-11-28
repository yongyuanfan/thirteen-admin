package services

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"thirteen-admin/app/models"
	"thirteen-admin/internal/base/service"
	"thirteen-admin/internal/config"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestGetRoutersKeepsNullComponentDirectories(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "settings.yml")
	if err := os.WriteFile(configPath, []byte(`application:
  mode: dev
  http:
    enabled: true
    port: 8080
  jwt:
    secret: test-secret-for-router-test
  features:
    code_gen_enabled: false
    swagger_enabled: false
`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := config.Load(configPath); err != nil {
		t.Fatalf("load config: %v", err)
	}
	db, err := gorm.Open(sqlite.Open("file:authrouter?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(1)
	defer sqlDB.Close()
	if err := db.AutoMigrate(&models.User{}, &models.Role{}, &models.Menu{}, &models.UserRole{}, &models.RoleMenu{}); err != nil {
		t.Fatal(err)
	}
	role := models.Role{RoleName: "admin", RoleKey: "admin", RoleSort: 1, DataScope: "1", Status: "0", DelFlag: "0"}
	if err := db.Create(&role).Error; err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	user := models.User{UserName: "router-admin", NickName: "admin", Status: "0", DelFlag: "0", PwdUpdateDate: &now}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&models.UserRole{UserID: user.ID, RoleID: role.ID}).Error; err != nil {
		t.Fatal(err)
	}
	// 目录菜单的 component 是 NULL；过滤代码生成菜单时不能因三值逻辑把目录排除。
	if err := db.Exec("INSERT INTO sys_menu (menu_name, parent_id, menu_type, status, component) VALUES ('系统管理', 0, 'M', '0', NULL)").Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("INSERT INTO sys_menu (menu_name, parent_id, menu_type, status, path, component) VALUES ('代码生成', 0, 'C', '0', 'gen', 'tool/gen/index')").Error; err != nil {
		t.Fatal(err)
	}
	svc := &AuthService{Service: service.New(db)}
	data, err := svc.GetRouters(user.ID)
	if err != nil {
		t.Fatalf("get routers: %v", err)
	}
	encoded, _ := json.Marshal(data)
	if !strings.Contains(string(encoded), "系统管理") {
		t.Fatalf("NULL-component directory was filtered out: %s", encoded)
	}
	if strings.Contains(string(encoded), "代码生成") {
		t.Fatalf("disabled codegen menu leaked: %s", encoded)
	}
}
