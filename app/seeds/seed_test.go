package seeds

import (
	"testing"

	"thirteen-admin/app/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestCleanupObsoleteRemovesToolMenus(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:seedcleanup?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(1)
	defer sqlDB.Close()
	if err := db.AutoMigrate(&models.Menu{}, &models.RoleMenu{}); err != nil {
		t.Fatal(err)
	}
	toolDir := models.Menu{MenuName: "系统工具", Path: "tool", MenuType: "M", Status: "0", Component: ""}
	toolChild := models.Menu{MenuName: "代码生成", Path: "gen", Component: "tool/gen/index", MenuType: "C", Status: "0"}
	system := models.Menu{MenuName: "系统管理", Path: "system", MenuType: "M", Status: "0"}
	for _, m := range []*models.Menu{&toolDir, &toolChild, &system} {
		if err := db.Create(m).Error; err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Create(&models.RoleMenu{RoleID: 2, MenuID: toolChild.ID}).Error; err != nil {
		t.Fatal(err)
	}
	if err := CleanupObsolete(db); err != nil {
		t.Fatalf("cleanup: %v", err)
	}
	var toolCount int64
	db.Model(&models.Menu{}).Where("path = ? OR component LIKE ?", "tool", "tool/%").Count(&toolCount)
	if toolCount != 0 {
		t.Fatalf("tool menus remain: %d", toolCount)
	}
	var systemCount int64
	db.Model(&models.Menu{}).Where("path = ?", "system").Count(&systemCount)
	if systemCount != 1 {
		t.Fatalf("non-tool menu was removed")
	}
	var grants int64
	db.Model(&models.RoleMenu{}).Where("menu_id = ?", toolChild.ID).Count(&grants)
	if grants != 0 {
		t.Fatalf("tool role grant remains")
	}
}
