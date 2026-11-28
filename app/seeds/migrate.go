package seeds

import (
	"fmt"

	"thirteen-admin/app/models"

	"gorm.io/gorm"
)

// AutoMigrate 迁移全部业务表。
func AutoMigrate(db *gorm.DB) error {
	if db.Migrator().HasTable("sys_user") {
		var duplicates int64
		if err := db.Raw("SELECT COUNT(*) FROM (SELECT user_name FROM sys_user GROUP BY user_name HAVING COUNT(*) > 1) AS dup").Scan(&duplicates).Error; err != nil {
			return fmt.Errorf("检查重复用户名失败: %w", err)
		}
		if duplicates > 0 {
			return fmt.Errorf("sys_user.user_name 存在 %d 组重复值，无法创建唯一索引；请先清理重复账号再启动", duplicates)
		}
	}
	return db.AutoMigrate(
		&models.Dept{},
		&models.User{},
		&models.Post{},
		&models.Role{},
		&models.Menu{},
		&models.UserRole{},
		&models.RoleMenu{},
		&models.RoleDept{},
		&models.UserPost{},
		&models.OperLog{},
		&models.DictType{},
		&models.DictData{},
		&models.Config{},
		&models.Logininfor{},
		&models.Job{},
		&models.JobLog{},
		&models.Notice{},
		&models.NoticeRead{},
		&models.GenTable{},
		&models.GenTableColumn{},
	)
}
