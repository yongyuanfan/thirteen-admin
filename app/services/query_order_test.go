package services

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func newDryRunDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(mysql.New(mysql.Config{
		DSN:                       "root:root@tcp(127.0.0.1:1)/x?parseTime=true",
		SkipInitializeWithVersion: true,
	}), &gorm.Config{DryRun: true, DisableAutomaticPing: true})
	if err != nil {
		t.Fatalf("open dry-run db: %v", err)
	}
	return db
}

func orderSQL(t *testing.T, query string, allowed ...string) string {
	t.Helper()
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/list?"+query, nil)
	var rows []struct{ ID int }
	stmt := ApplyOrder(newDryRunDB(t).Table("sys_user"), c, "id asc", allowed...).Find(&rows).Statement
	return stmt.SQL.String()
}

func TestApplyOrderRejectsInjection(t *testing.T) {
	sql := orderSQL(t, "orderByColumn=id%20desc,(select%201)&isAsc=desc", "id", "created_at")
	if !strings.Contains(sql, "ORDER BY id asc") {
		t.Fatalf("expected fallback order, got %q", sql)
	}
	if strings.Contains(sql, "select 1") {
		t.Fatalf("injection leaked into SQL: %q", sql)
	}
}

func TestApplyOrderAllowsWhitelistedColumn(t *testing.T) {
	sql := orderSQL(t, "orderByColumn=createdAt&isAsc=desc", "id", "created_at")
	if !strings.Contains(sql, "ORDER BY created_at desc") {
		t.Fatalf("expected whitelisted order, got %q", sql)
	}
}

func TestApplyOrderRejectsUnknownColumn(t *testing.T) {
	sql := orderSQL(t, "orderByColumn=password&isAsc=asc", "id", "created_at")
	if !strings.Contains(sql, "ORDER BY id asc") {
		t.Fatalf("expected fallback for unknown column, got %q", sql)
	}
}
