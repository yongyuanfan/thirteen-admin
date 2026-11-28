package services

import (
	"strconv"
	"strings"
	"sync"
	"time"

	"thirteen-admin/app/models"

	"gorm.io/gorm"
)

var (
	passwordExpireMu    sync.Mutex
	passwordExpireDays  int
	passwordExpireUntil time.Time
)

// PasswordExpired 判断密码是否超过 sys.account.passwordExpireDays 配置的天数。
// 配置缺失或 <=0 表示不启用过期策略。
func PasswordExpired(db *gorm.DB, updatedAt *time.Time) bool {
	if updatedAt == nil || updatedAt.IsZero() {
		return false
	}
	days := passwordExpireDaysCached(db)
	if days <= 0 {
		return false
	}
	return time.Since(*updatedAt) > time.Duration(days)*24*time.Hour
}

func passwordExpireDaysCached(db *gorm.DB) int {
	passwordExpireMu.Lock()
	defer passwordExpireMu.Unlock()
	if time.Now().Before(passwordExpireUntil) {
		return passwordExpireDays
	}
	passwordExpireUntil = time.Now().Add(time.Minute)
	var cfg models.Config
	if err := db.Where("config_key = ?", "sys.account.passwordExpireDays").First(&cfg).Error; err != nil {
		return 0
	}
	days, err := strconv.Atoi(strings.TrimSpace(cfg.ConfigValue))
	if err != nil || days < 0 {
		days = 0
	}
	passwordExpireDays = days
	return days
}
