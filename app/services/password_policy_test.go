package services

import (
	"testing"
	"time"

	"thirteen-admin/app/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestPasswordExpired(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:passwordpolicy?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(1)
	defer sqlDB.Close()
	if err := db.AutoMigrate(&models.Config{}); err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&models.Config{ConfigKey: "sys.account.passwordExpireDays", ConfigValue: "30"}).Error; err != nil {
		t.Fatal(err)
	}
	passwordExpireUntil = time.Time{}
	old := time.Now().AddDate(0, 0, -31)
	if !PasswordExpired(db, &old) {
		t.Fatal("expected old password to be expired")
	}
	recent := time.Now().AddDate(0, 0, -1)
	if PasswordExpired(db, &recent) {
		t.Fatal("recent password must not be expired")
	}
	if err := db.Model(&models.Config{}).Where("config_key = ?", "sys.account.passwordExpireDays").Update("config_value", "0").Error; err != nil {
		t.Fatal(err)
	}
	passwordExpireUntil = time.Time{}
	if PasswordExpired(db, &old) {
		t.Fatal("disabled policy must not expire passwords")
	}
}
