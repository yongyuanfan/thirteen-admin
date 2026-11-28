package services

import (
	"errors"
	"fmt"

	"gorm.io/gorm"
)

var (
	// ErrProtectedUser 超级管理员账号受保护，不能被其他账号操作。
	ErrProtectedUser = errors.New("不允许操作超级管理员用户")
	// ErrProtectedRole 超级管理员角色受保护。
	ErrProtectedRole = errors.New("不允许操作超级管理员角色")
	// ErrPrivilegeEscalation 不允许授予超出操作者自身权限范围的角色或菜单。
	ErrPrivilegeEscalation = errors.New("不能授予超出自身权限范围的角色或菜单")
)

// EnsureUserTargetAllowed 校验操作者是否有权操作目标用户。
func EnsureUserTargetAllowed(db *gorm.DB, actorID, targetID uint) error {
	if targetID == 0 {
		return errors.New("用户不存在")
	}
	admin, err := IsAdminUser(db, actorID)
	if err != nil {
		return err
	}
	if targetID == 1 && actorID != 1 {
		return ErrProtectedUser
	}
	if admin {
		return nil
	}
	var targetRoles []string
	if err := db.Table("sys_role r").
		Joins("JOIN sys_user_role ur ON ur.role_id = r.id").
		Where("ur.user_id = ? AND r.del_flag = ?", targetID, "0").
		Pluck("r.role_key", &targetRoles).Error; err != nil {
		return err
	}
	if isAdminRole(targetRoles) {
		return ErrProtectedUser
	}
	return nil
}

// EnsureRoleTargetAllowed 校验操作者是否有权操作目标角色。
func EnsureRoleTargetAllowed(actorID, roleID uint) error {
	if roleID == 0 {
		return errors.New("角色不存在")
	}
	if roleID == 1 && actorID != 1 {
		return ErrProtectedRole
	}
	return nil
}

// EnsureRolesAssignable 校验操作者能否把给定角色授予用户，防止越权提权。
func EnsureRolesAssignable(db *gorm.DB, actorID uint, roleIDs []uint) error {
	if len(roleIDs) == 0 {
		return nil
	}
	admin, err := IsAdminUser(db, actorID)
	if err != nil {
		return err
	}
	if admin {
		return nil
	}
	actorPerms, err := actorPermissionSet(db, actorID)
	if err != nil {
		return err
	}
	var roles []struct {
		ID        uint
		RoleKey   string
		DataScope string
	}
	if err := db.Table("sys_role").
		Select("id, role_key, data_scope").
		Where("id IN ? AND del_flag = ?", roleIDs, "0").
		Find(&roles).Error; err != nil {
		return err
	}
	if len(roles) != len(uniqueIDs(roleIDs)) {
		return errors.New("包含不存在的角色")
	}
	for _, role := range roles {
		if role.RoleKey == "admin" {
			return ErrPrivilegeEscalation
		}
		if role.DataScope == "1" {
			return ErrPrivilegeEscalation
		}
		perms, err := rolePermissionSet(db, role.ID)
		if err != nil {
			return err
		}
		if !permissionSubset(perms, actorPerms) {
			return ErrPrivilegeEscalation
		}
	}
	return nil
}

// EnsureRoleManageable 校验操作者能否管理某个已存在角色。
// 非超级管理员只能管理权限范围不超过自身的、非 admin 角色。
func EnsureRoleManageable(db *gorm.DB, actorID, roleID uint) error {
	admin, err := IsAdminUser(db, actorID)
	if err != nil {
		return err
	}
	var role struct {
		ID      uint
		RoleKey string
	}
	if err := db.Table("sys_role").
		Select("id, role_key").
		Where("id = ? AND del_flag = ?", roleID, "0").
		Take(&role).Error; err != nil {
		return errors.New("角色不存在")
	}
	if admin {
		return nil
	}
	if role.RoleKey == "admin" {
		return ErrProtectedRole
	}
	actorPerms, err := actorPermissionSet(db, actorID)
	if err != nil {
		return err
	}
	perms, err := rolePermissionSet(db, roleID)
	if err != nil {
		return err
	}
	if !permissionSubset(perms, actorPerms) {
		return ErrPrivilegeEscalation
	}
	return nil
}

// EnsureDataScopeAllowed 非超级管理员不能创建/切换到“全部数据”范围。
func EnsureDataScopeAllowed(db *gorm.DB, actorID uint, dataScope string) error {
	if dataScope != "1" {
		return nil
	}
	admin, err := IsAdminUser(db, actorID)
	if err != nil {
		return err
	}
	if !admin {
		return ErrPrivilegeEscalation
	}
	return nil
}

// EnsureMenusGrantable 校验操作者能否把菜单权限授予角色。
func EnsureMenusGrantable(db *gorm.DB, actorID uint, menuIDs []uint) error {
	if len(menuIDs) == 0 {
		return nil
	}
	var menuCount int64
	if err := db.Table("sys_menu").Where("id IN ?", uniqueIDs(menuIDs)).Count(&menuCount).Error; err != nil {
		return err
	}
	if int(menuCount) != len(uniqueIDs(menuIDs)) {
		return errors.New("包含不存在的菜单")
	}
	admin, err := IsAdminUser(db, actorID)
	if err != nil {
		return err
	}
	if admin {
		return nil
	}
	actorPerms, err := actorPermissionSet(db, actorID)
	if err != nil {
		return err
	}
	var perms []string
	if err := db.Table("sys_menu").
		Where("id IN ? AND perms <> '' AND perms IS NOT NULL", menuIDs).
		Pluck("perms", &perms).Error; err != nil {
		return err
	}
	if !permissionSubset(perms, actorPerms) {
		return ErrPrivilegeEscalation
	}
	return nil
}

// EnsureRoleKeyAllowed 非超级管理员不能创建/改名出 admin 角色。
func EnsureRoleKeyAllowed(db *gorm.DB, actorID uint, roleKey string) error {
	if roleKey != "admin" {
		return nil
	}
	admin, err := IsAdminUser(db, actorID)
	if err != nil {
		return err
	}
	if !admin {
		return ErrPrivilegeEscalation
	}
	return nil
}

func actorPermissionSet(db *gorm.DB, actorID uint) (map[string]struct{}, error) {
	roles, err := RoleKeysFor(db, actorID)
	if err != nil {
		return nil, err
	}
	perms, err := PermissionsFor(db, actorID, roles)
	if err != nil {
		return nil, err
	}
	set := make(map[string]struct{}, len(perms))
	for _, p := range perms {
		set[p] = struct{}{}
	}
	return set, nil
}

func rolePermissionSet(db *gorm.DB, roleID uint) ([]string, error) {
	var perms []string
	err := db.Table("sys_menu m").
		Joins("JOIN sys_role_menu rm ON rm.menu_id = m.id").
		Where("rm.role_id = ? AND m.perms <> '' AND m.perms IS NOT NULL", roleID).
		Pluck("m.perms", &perms).Error
	return perms, err
}

func permissionSubset(required []string, owned map[string]struct{}) bool {
	if _, all := owned["*:*:*"]; all {
		return true
	}
	for _, p := range required {
		if _, ok := owned[p]; !ok {
			return false
		}
	}
	return true
}

func uniqueIDs(ids []uint) []uint {
	seen := make(map[uint]struct{}, len(ids))
	out := make([]uint, 0, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

// WrapAccessError 为对象级校验错误补充上下文，便于 handler 返回可读信息。
func WrapAccessError(prefix string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", prefix, err)
}
