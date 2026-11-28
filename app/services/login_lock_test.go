package services

import (
	"strings"
	"testing"
)

func TestLoginLockKeyIsScopedToIP(t *testing.T) {
	admin := loginLockKey("admin", "203.0.113.8")
	other := loginLockKey("admin", "198.51.100.4")
	if admin == other {
		t.Fatal("lock key must differ by client IP")
	}
	if !strings.Contains(admin, "admin") || !strings.Contains(admin, "203.0.113.8") {
		t.Fatalf("unexpected lock key %s", admin)
	}
}
