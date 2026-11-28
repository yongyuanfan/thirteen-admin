package middlewares

import (
	"strings"
	"testing"
)

func TestSanitizeOperParamMasksSensitiveJSON(t *testing.T) {
	got := sanitizeOperParam([]byte(`{"userName":"alice","password":"secret","nested":{"refreshToken":"r1"},"count":2}`))
	if strings.Contains(got, "secret") || strings.Contains(got, "r1") {
		t.Fatalf("sensitive value leaked: %s", got)
	}
	if !strings.Contains(got, "alice") || !strings.Contains(got, "count") {
		t.Fatalf("non-sensitive fields lost: %s", got)
	}
	if !strings.Contains(got, `"password":"***"`) {
		t.Fatalf("password not masked: %s", got)
	}
}

func TestSanitizeOperParamMasksFormStyleBody(t *testing.T) {
	got := sanitizeOperParam([]byte(`password=secret&user=alice`))
	if strings.Contains(got, "secret") {
		t.Fatalf("sensitive value leaked: %s", got)
	}
	if !strings.Contains(got, "alice") {
		t.Fatalf("non-sensitive data lost: %s", got)
	}
}

func TestOperLogSkipPaths(t *testing.T) {
	for _, path := range []string{"/login", "/system/user/resetPwd", "/common/upload"} {
		if !isOperLogSkippedPath(path) {
			t.Fatalf("expected %s to be skipped", path)
		}
	}
	if isOperLogSkippedPath("/system/user") {
		t.Fatal("normal path should not be skipped")
	}
}
