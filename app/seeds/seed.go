package seeds

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"thirteen-admin/app/models"
	"thirteen-admin/internal/utils/pathx"

	"gorm.io/gorm"
)

// CleanupObsolete 清理已废弃的菜单与关联（幂等）。
func CleanupObsolete(db *gorm.DB) error {
	var ids []uint
	if err := db.Model(&models.Menu{}).
		Where("path = ? OR component = ? OR perms = ?", "druid", "monitor/druid/index", "monitor:druid:list").
		Pluck("id", &ids).Error; err != nil {
		return fmt.Errorf("find druid menus: %w", err)
	}
	if len(ids) == 0 {
		return nil
	}
	if err := db.Where("menu_id IN ?", ids).Delete(&models.RoleMenu{}).Error; err != nil {
		return fmt.Errorf("delete druid role_menu: %w", err)
	}
	if err := db.Where("id IN ?", ids).Delete(&models.Menu{}).Error; err != nil {
		return fmt.Errorf("delete druid menus: %w", err)
	}
	return nil
}

// SeedIfEmpty 当数据库为空时执行 thirteen-admin.sql 初始化；返回是否执行了种子。
// 为避免清空已有数据，只要任一核心业务表非空就拒绝自动种子。
func SeedIfEmpty(db *gorm.DB) (bool, error) {
	var count int64
	if err := db.Model(&models.User{}).Count(&count).Error; err != nil {
		return false, fmt.Errorf("count users: %w", err)
	}
	if count > 0 {
		return false, nil
	}
	for _, table := range []string{"sys_dept", "sys_role", "sys_menu", "sys_post", "sys_config", "sys_dict_type", "sys_dict_data"} {
		if err := db.Table(table).Count(&count).Error; err != nil {
			return false, fmt.Errorf("count %s: %w", table, err)
		}
		if count > 0 {
			return false, fmt.Errorf("数据库已部分初始化（%s 非空），拒绝执行种子以避免覆盖数据", table)
		}
	}
	sqlPath, err := locateSeedSQL()
	if err != nil {
		return false, err
	}
	raw, err := os.ReadFile(sqlPath)
	if err != nil {
		return false, fmt.Errorf("read thirteen-admin.sql: %w", err)
	}
	stmts := splitSQL(string(raw))
	if err := db.Transaction(func(tx *gorm.DB) error {
		for _, stmt := range stmts {
			stmt = strings.TrimSpace(stmt)
			if stmt == "" {
				continue
			}
			if err := tx.Exec(stmt).Error; err != nil {
				return fmt.Errorf("exec sql: %w\nstmt: %s", err, truncate(stmt, 120))
			}
		}
		return nil
	}); err != nil {
		return false, err
	}
	return true, nil
}

func locateSeedSQL() (string, error) {
	candidates := []string{
		"docs/thirteen-admin.sql",
		filepath.Join(pathx.ResolveProjectRoot(), "docs", "thirteen-admin.sql"),
	}
	for _, c := range candidates {
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			return c, nil
		}
	}
	return "", fmt.Errorf("docs/thirteen-admin.sql not found")
}

func splitSQL(s string) []string {
	var out []string
	var b strings.Builder
	lines := strings.Split(s, "\n")
	for _, line := range lines {
		trim := strings.TrimSpace(line)
		if trim == "" || strings.HasPrefix(trim, "--") {
			continue
		}
		b.WriteString(line)
		b.WriteByte('\n')
		if strings.HasSuffix(trim, ";") {
			out = append(out, b.String())
			b.Reset()
		}
	}
	if rem := strings.TrimSpace(b.String()); rem != "" {
		out = append(out, rem)
	}
	return out
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
