package services

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestToSnake(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"createdAt", "created_at"},
		{"updatedAt", "updated_at"},
		{"createdBy", "created_by"},
		{"updatedBy", "updated_by"},
		{"tableName", "table_name"},
		{"operTime", "oper_time"},
	}
	for _, tt := range tests {
		if got := toSnake(tt.in); got != tt.want {
			t.Errorf("toSnake(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestParsePageExportCap(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/list?pageNum=1&pageSize=100000", nil)
	if page := ParsePage(c); page.PageSize != 500 {
		t.Fatalf("normal page size cap = %d, want 500", page.PageSize)
	}
	c.Set("exportAll", true)
	if page := ParsePage(c); page.PageSize != 10000 {
		t.Fatalf("export page size cap = %d, want 10000", page.PageSize)
	}
}
