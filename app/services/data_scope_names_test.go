package services

import (
	"testing"

	"thirteen-admin/app/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestVisibleUserNamesRespectsDepartment(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:datascope-names?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqlDB.Close() })
	if err := db.AutoMigrate(&models.User{}, &models.Role{}, &models.UserRole{}); err != nil {
		t.Fatal(err)
	}
	deptA := uint(10)
	deptB := uint(20)
	if err := db.Create(&models.Role{RoleName: "部门", RoleKey: "dept", DataScope: "3", Status: "0", DelFlag: "0"}).Error; err != nil {
		t.Fatal(err)
	}
	var role models.Role
	if err := db.Where("role_key = ?", "dept").First(&role).Error; err != nil {
		t.Fatal(err)
	}
	alice := models.User{UserName: "alice", NickName: "alice", Password: "x", Status: "0", DelFlag: "0", DeptID: &deptA}
	bob := models.User{UserName: "bob", NickName: "bob", Password: "x", Status: "0", DelFlag: "0", DeptID: &deptB}
	if err := db.Create(&alice).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&bob).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&models.UserRole{UserID: alice.ID, RoleID: role.ID}).Error; err != nil {
		t.Fatal(err)
	}

	all, names, err := VisibleUserNames(db, alice.ID)
	if err != nil {
		t.Fatal(err)
	}
	if all || len(names) != 1 || names[0] != "alice" {
		t.Fatalf("expected only alice, all=%v names=%v", all, names)
	}
	if err := EnsureUserNameInScope(db, alice.ID, "bob"); err == nil {
		t.Fatal("alice must not see bob")
	}
}
