package seeds

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"thirteen-admin/app/models"
	"thirteen-admin/internal/utils/pathx"

	"gorm.io/gorm"
)

var safeTableName = regexp.MustCompile(`^[A-Za-z0-9_]+$`)

// CleanupObsolete 清理已废弃的菜单与关联（幂等）。
// 目前清理：druid 监控菜单、系统工具模块（含代码生成/表单构建/系统接口）及其旧表。
func CleanupObsolete(db *gorm.DB) error {
	if err := cleanupMenus(db, "druid",
		"path = ? OR component = ? OR perms = ?", "druid", "monitor/druid/index", "monitor:druid:list"); err != nil {
		return err
	}
	if err := cleanupMenus(db, "tool",
		"path = ? OR component LIKE ? OR perms LIKE ?", "tool", "tool/%", "tool:%"); err != nil {
		return err
	}
	for _, table := range []string{"gen_table_column", "gen_table"} {
		if db.Migrator().HasTable(table) {
			if err := db.Migrator().DropTable(table); err != nil {
				return fmt.Errorf("drop obsolete table %s: %w", table, err)
			}
		}
	}
	return nil
}

func cleanupMenus(db *gorm.DB, label, query string, args ...any) error {
	var ids []uint
	if err := db.Model(&models.Menu{}).Where(query, args...).Pluck("id", &ids).Error; err != nil {
		return fmt.Errorf("find %s menus: %w", label, err)
	}
	if len(ids) == 0 {
		return nil
	}
	if err := db.Where("menu_id IN ?", ids).Delete(&models.RoleMenu{}).Error; err != nil {
		return fmt.Errorf("delete %s role_menu: %w", label, err)
	}
	if err := db.Where("id IN ?", ids).Delete(&models.Menu{}).Error; err != nil {
		return fmt.Errorf("delete %s menus: %w", label, err)
	}
	return nil
}

// SeedIfEmpty 当数据库为空时执行 thirteen-admin.sql 初始化；返回是否执行了种子。
// 为避免清空已有数据，只要任一核心业务表非空就拒绝自动种子。
// AutoMigrate 会按模型字段顺序建表，与 SQL 里的按位 INSERT 不一致，因此空库先删表，让种子脚本自己建表。
func SeedIfEmpty(db *gorm.DB) (bool, error) {
	if db.Migrator().HasTable(&models.User{}) {
		var count int64
		if err := db.Model(&models.User{}).Count(&count).Error; err != nil {
			return false, fmt.Errorf("count users: %w", err)
		}
		if count > 0 {
			return false, nil
		}
		for _, table := range []string{"sys_dept", "sys_role", "sys_menu", "sys_post", "sys_config", "sys_dict_type", "sys_dict_data"} {
			if !db.Migrator().HasTable(table) {
				continue
			}
			if err := db.Table(table).Count(&count).Error; err != nil {
				return false, fmt.Errorf("count %s: %w", table, err)
			}
			if count > 0 {
				return false, fmt.Errorf("数据库已部分初始化（%s 非空），拒绝执行种子以避免覆盖数据", table)
			}
		}
		if err := dropAllTables(db); err != nil {
			return false, err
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

func dropAllTables(db *gorm.DB) error {
	var tables []string
	if err := db.Raw("SELECT table_name FROM information_schema.tables WHERE table_schema = DATABASE() AND table_type = 'BASE TABLE'").Scan(&tables).Error; err != nil {
		return fmt.Errorf("list tables: %w", err)
	}
	if len(tables) == 0 {
		return nil
	}
	if err := db.Exec("SET FOREIGN_KEY_CHECKS = 0").Error; err != nil {
		return err
	}
	for _, table := range tables {
		if !safeTableName.MatchString(table) {
			return fmt.Errorf("refuse to drop unexpected table %q", table)
		}
		if err := db.Exec("DROP TABLE IF EXISTS `" + table + "`").Error; err != nil {
			return fmt.Errorf("drop %s: %w", table, err)
		}
	}
	if err := db.Exec("SET FOREIGN_KEY_CHECKS = 1").Error; err != nil {
		return err
	}
	return nil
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
