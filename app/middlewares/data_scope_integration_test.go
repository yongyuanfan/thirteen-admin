package middlewares

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"thirteen-admin/app/services"
	"thirteen-admin/internal/base/service"

	"github.com/gin-gonic/gin"
)

func listUserNames(t *testing.T, f authzFixture, actorID uint) []string {
	t.Helper()
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodGet, "/system/user/list", nil)
	c.Set("authUserID", actorID)
	svc := &services.UserService{Service: service.New(f.db)}
	total, rows, err := svc.List(c)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	names := make([]string, 0, len(rows))
	for _, row := range rows {
		names = append(names, row["userName"].(string))
	}
	if int(total) != len(rows) {
		t.Fatalf("total %d != rows %d", total, len(rows))
	}
	return names
}

func TestDataScopeFiltersUserList(t *testing.T) {
	f := setupAuthzFixture(t)
	names := listUserNames(t, f, f.lowID)
	if len(names) != 2 {
		t.Fatalf("expected 2 users in dept A, got %v", names)
	}
	for _, name := range names {
		if name == "viewer" {
			t.Fatalf("viewer from another dept leaked: %v", names)
		}
	}
	adminNames := listUserNames(t, f, f.adminID)
	if len(adminNames) != 3 {
		t.Fatalf("admin should see all users, got %v", adminNames)
	}
}

func TestObjectLevelAccess(t *testing.T) {
	f := setupAuthzFixture(t)
	if err := services.EnsureUserTargetAllowed(f.db, f.lowID, f.adminID); err == nil {
		t.Fatal("low user must not operate super admin")
	}
	if err := services.EnsureUserInDataScope(f.db, f.lowID, f.viewerID); err == nil {
		t.Fatal("low user must not operate user outside data scope")
	}
	if err := services.EnsureRolesAssignable(f.db, f.lowID, []uint{f.adminRoleID}); err == nil {
		t.Fatal("low user must not assign admin role")
	}
	if err := services.EnsureDataScopeAllowed(f.db, f.lowID, "1"); err == nil {
		t.Fatal("low user must not grant all-data scope")
	}
	if err := services.EnsureMenusGrantable(f.db, f.lowID, []uint{f.removeMenuID}); err == nil {
		t.Fatal("low user must not grant a permission they do not own")
	}
}
