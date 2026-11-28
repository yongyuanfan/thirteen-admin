package services

import (
	"fmt"

	"gorm.io/gorm"
)

// DataScope 描述当前用户可见的数据范围。
type DataScope struct {
	All      bool
	SelfOnly bool
	DeptIDs  []uint
}

// ResolveDataScope 根据用户启用角色计算数据范围。
// 1=全部，2=自定义部门，3=本部门，4=本部门及以下，5=仅本人；多角色取并集，任一全部即全部。
func ResolveDataScope(db *gorm.DB, userID uint) (DataScope, error) {
	roles, err := RoleKeysFor(db, userID)
	if err != nil {
		return DataScope{}, err
	}
	if isAdminRole(roles) {
		return DataScope{All: true}, nil
	}
	var roleRows []struct {
		ID        uint
		DataScope string
	}
	if err := db.Table("sys_role r").
		Select("r.id, r.data_scope").
		Joins("JOIN sys_user_role ur ON ur.role_id = r.id").
		Where("ur.user_id = ? AND r.status = ? AND r.del_flag = ?", userID, "0", "0").
		Find(&roleRows).Error; err != nil {
		return DataScope{}, err
	}
	if len(roleRows) == 0 {
		return DataScope{SelfOnly: true}, nil
	}
	var deptID *uint
	if err := db.Table("sys_user").Select("dept_id").Where("id = ?", userID).Scan(&deptID).Error; err != nil {
		return DataScope{}, err
	}

	scope := DataScope{SelfOnly: true}
	deptSet := map[uint]struct{}{}
	addDept := func(id uint) {
		if id == 0 {
			return
		}
		deptSet[id] = struct{}{}
		scope.SelfOnly = false
	}
	for _, role := range roleRows {
		switch role.DataScope {
		case "1":
			return DataScope{All: true}, nil
		case "2":
			var ids []uint
			if err := db.Table("sys_role_dept").Where("role_id = ?", role.ID).Pluck("dept_id", &ids).Error; err != nil {
				return DataScope{}, err
			}
			for _, id := range ids {
				addDept(id)
			}
		case "3":
			if deptID != nil {
				addDept(*deptID)
			}
		case "4":
			if deptID != nil {
				ids, err := childDeptIDs(db, *deptID)
				if err != nil {
					return DataScope{}, err
				}
				for _, id := range ids {
					addDept(id)
				}
			}
		case "5":
			// 仅本人，保持 SelfOnly
		default:
			// 未知范围按最小权限处理。
		}
	}
	for id := range deptSet {
		scope.DeptIDs = append(scope.DeptIDs, id)
	}
	if len(scope.DeptIDs) > 0 {
		scope.SelfOnly = false
	}
	return scope, nil
}

func childDeptIDs(db *gorm.DB, deptID uint) ([]uint, error) {
	if deptID == 0 {
		return nil, nil
	}
	var ids []uint
	err := db.Table("sys_dept").
		Where("del_flag = ? AND (id = ? OR ancestors LIKE ? OR ancestors LIKE ?)", "0", deptID,
			fmt.Sprintf("%%,%d,%%", deptID), fmt.Sprintf("%%,%d", deptID)).
		Pluck("id", &ids).Error
	return ids, err
}

// EnsureUserInDataScope 校验目标用户是否在当前操作者的数据范围内。
func EnsureUserInDataScope(db *gorm.DB, actorID, targetID uint) error {
	scope, err := ResolveDataScope(db, actorID)
	if err != nil {
		return err
	}
	if scope.All {
		return nil
	}
	if targetID == actorID {
		return nil
	}
	if scope.SelfOnly {
		return ErrPrivilegeEscalation
	}
	var deptID *uint
	if err := db.Table("sys_user").Select("dept_id").Where("id = ? AND del_flag = ?", targetID, "0").Scan(&deptID).Error; err != nil {
		return err
	}
	if deptID == nil {
		return ErrPrivilegeEscalation
	}
	for _, id := range scope.DeptIDs {
		if id == *deptID {
			return nil
		}
	}
	return ErrPrivilegeEscalation
}

// EnsureDeptInDataScope 校验目标部门是否在当前操作者数据范围内。
func EnsureDeptInDataScope(db *gorm.DB, actorID uint, deptID *uint) error {
	if deptID == nil {
		return nil
	}
	scope, err := ResolveDataScope(db, actorID)
	if err != nil {
		return err
	}
	if scope.All {
		return nil
	}
	if scope.SelfOnly {
		return ErrPrivilegeEscalation
	}
	for _, id := range scope.DeptIDs {
		if id == *deptID {
			return nil
		}
	}
	return ErrPrivilegeEscalation
}
