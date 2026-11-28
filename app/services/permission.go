package services

import (
	"errors"
	"time"

	"gorm.io/gorm"
)

// 权限查询集中实现，供 auth service 与路由中间件共用。
// 所有查询都使用请求级 DB（已带 context），避免在中间件里另开连接。

// RoleKeysFor 返回用户启用中的角色权限字符。
func RoleKeysFor(db *gorm.DB, userID uint) ([]string, error) {
	var keys []string
	err := db.Table("sys_role r").
		Joins("JOIN sys_user_role ur ON ur.role_id = r.id").
		Where("ur.user_id = ? AND r.status = ? AND r.del_flag = ?", userID, "0", "0").
		Pluck("r.role_key", &keys).Error
	if err != nil {
		return nil, err
	}
	if keys == nil {
		keys = []string{}
	}
	return keys, nil
}

// PermissionsFor 返回用户通过启用角色获得的菜单权限标识。
func PermissionsFor(db *gorm.DB, userID uint, roles []string) ([]string, error) {
	if isAdminRole(roles) {
		return []string{"*:*:*"}, nil
	}
	var perms []string
	err := db.Table("sys_menu m").
		Joins("JOIN sys_role_menu rm ON rm.menu_id = m.id").
		Joins("JOIN sys_user_role ur ON ur.role_id = rm.role_id").
		Joins("JOIN sys_role r ON r.id = rm.role_id").
		Where("ur.user_id = ? AND r.status = ? AND r.del_flag = ? AND m.status = ? AND m.perms <> '' AND m.perms IS NOT NULL", userID, "0", "0", "0").
		Distinct().
		Pluck("m.perms", &perms).Error
	if err != nil {
		return nil, err
	}
	if perms == nil {
		perms = []string{}
	}
	return perms, nil
}

// HasAnyPermission 判断用户是否具备任一所需权限；admin 直接放行。
func HasAnyPermission(db *gorm.DB, userID uint, required ...string) (bool, error) {
	if len(required) == 0 {
		return false, nil
	}
	roles, err := RoleKeysFor(db, userID)
	if err != nil {
		return false, err
	}
	if isAdminRole(roles) {
		return true, nil
	}
	perms, err := PermissionsFor(db, userID, roles)
	if err != nil {
		return false, err
	}
	owned := make(map[string]struct{}, len(perms))
	for _, p := range perms {
		owned[p] = struct{}{}
	}
	for _, want := range required {
		if _, ok := owned[want]; ok {
			return true, nil
		}
	}
	return false, nil
}

// IsAdminUser 判断用户是否拥有超级管理员角色。
func IsAdminUser(db *gorm.DB, userID uint) (bool, error) {
	roles, err := RoleKeysFor(db, userID)
	if err != nil {
		return false, err
	}
	return isAdminRole(roles), nil
}

// UserSecurityState 一次查询返回账号可用性与密码是否满足首次/过期策略。
func UserSecurityState(db *gorm.DB, userID uint) (active bool, passwordOK bool, err error) {
	var row struct {
		Status        string
		DelFlag       string
		PwdUpdateDate *time.Time
	}
	if err := db.Table("sys_user").
		Select("status, del_flag, pwd_update_date").
		Where("id = ?", userID).
		Take(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, false, nil
		}
		return false, false, err
	}
	active = row.Status == "0" && row.DelFlag == "0"
	passwordOK = row.PwdUpdateDate != nil && !row.PwdUpdateDate.IsZero() && !PasswordExpired(db, row.PwdUpdateDate)
	return active, passwordOK, nil
}
