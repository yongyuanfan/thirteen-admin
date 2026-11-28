package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "settings.yml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func baseConfig(secret, password string) string {
	return `application:
  mode: prod
  http:
    enabled: true
    host: 0.0.0.0
    port: 8080
  jwt:
    secret: ` + secret + `
  database:
    driver: mysql
    mysql:
      host: localhost
      port: 3306
      user: root
      password: ` + password + `
      database: thirteen-admin
  cache:
    driver: redis
    redis:
      host: localhost
      port: 6379
      password: StrongRedisPass1!
`
}

func TestProductionConfigRejectsDefaultSecret(t *testing.T) {
	if err := Load(writeConfig(t, baseConfig("your-jwt-secret", "StrongDbPass1!"))); err == nil {
		t.Fatal("expected default jwt secret to be rejected")
	}
}

func TestProductionConfigRejectsWeakDatabasePassword(t *testing.T) {
	secret := strings.Repeat("a", 32)
	if err := Load(writeConfig(t, baseConfig(secret, "123456"))); err == nil {
		t.Fatal("expected default database password to be rejected")
	}
}

func TestProductionConfigAcceptsStrongValues(t *testing.T) {
	t.Setenv("TEST_JWT_SECRET", strings.Repeat("b", 40))
	t.Setenv("TEST_DB_PASSWORD", "StrongDbPass1!")
	content := baseConfig("${TEST_JWT_SECRET}", "${TEST_DB_PASSWORD}")
	if err := Load(writeConfig(t, content)); err != nil {
		t.Fatalf("expected valid config, got %v", err)
	}
	if len(GetApplication().JWT.Secret) != 40 {
		t.Fatalf("env expansion failed: %q", GetApplication().JWT.Secret)
	}
}

func TestProductionConfigRejectsFileCache(t *testing.T) {
	content := strings.Replace(baseConfig(strings.Repeat("a", 32), "StrongDbPass1!"), "driver: redis", "driver: file", 1)
	if err := Load(writeConfig(t, content)); err == nil {
		t.Fatal("expected file cache to be rejected in production")
	}
}
