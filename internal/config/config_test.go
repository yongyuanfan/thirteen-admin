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

func TestEnvOverridesAllSections(t *testing.T) {
	path := writeConfig(t, `application:
  mode: prod
  name: base
  http:
    enabled: true
    host: 1.2.3.4
    port: 8080
    trusted_proxies: []
  jwt:
    secret: base-secret
    expires_in: 1
    refresh_expires_in: 2
    auto_refresh_token: false
    auto_revoke_token: false
  logging:
    enabled: false
    level: warn
    file_path: runtime/logs/base.log
  database:
    driver: mysql
    auto_migrate: false
    mysql:
      host: base
      port: 3306
      user: base
      password: base
      database: base
      charset: utf8mb4
    postgres:
      host: base
      port: 5432
      user: base
      password: base
      database: base
      sslmode: disable
  cache:
    driver: file
    file:
      path: runtime/cache
    redis:
      host: base
      port: 6379
      password: base
      db: 0
  features:
    code_gen_enabled: false
    swagger_enabled: false
`)
	envs := map[string]string{
		"APP_MODE": "dev", "APP_NAME": "env-app",
		"HTTP_ENABLED": "false", "HTTP_HOST": "0.0.0.0", "HTTP_PORT": "9090",
		"HTTP_TRUSTED_PROXIES": "127.0.0.1, 10.0.0.0/8",
		"JWT_SECRET":           "0123456789012345678901234567890123456789",
		"JWT_EXPIRES_IN":       "60", "JWT_REFRESH_EXPIRES_IN": "120",
		"JWT_AUTO_REFRESH_TOKEN": "false", "JWT_AUTO_REVOKE_TOKEN": "false",
		"LOG_ENABLED": "true", "LOG_LEVEL": "debug", "LOG_FILE_PATH": "/tmp/env.log",
		"DATABASE_DRIVER": "postgres", "DATABASE_AUTO_MIGRATE": "false",
		"MYSQL_HOST": "mysql-env", "MYSQL_PORT": "3307", "MYSQL_USER": "mysql-user",
		"MYSQL_PASSWORD": "mysql-pass", "MYSQL_DATABASE": "mysql-db", "MYSQL_CHARSET": "utf8mb4",
		"POSTGRES_HOST": "pg-env", "POSTGRES_PORT": "5433", "POSTGRES_USER": "pg-user",
		"POSTGRES_PASSWORD": "pg-pass", "POSTGRES_DATABASE": "pg-db", "POSTGRES_SSLMODE": "require",
		"CACHE_DRIVER": "redis", "CACHE_FILE_PATH": "/tmp/env-cache",
		"REDIS_HOST": "redis-env", "REDIS_PORT": "6380", "REDIS_PASSWORD": "redis-pass", "REDIS_DB": "2",
		"FEATURE_CODE_GEN_ENABLED": "true", "FEATURE_SWAGGER_ENABLED": "true",
	}
	for k, v := range envs {
		t.Setenv(k, v)
	}
	if err := Load(path); err != nil {
		t.Fatalf("load: %v", err)
	}
	app := GetApplication()
	checks := []struct {
		name string
		got  any
		want any
	}{
		{"mode", app.Mode, "dev"}, {"name", app.Name, "env-app"},
		{"http.enabled", app.HTTP.Enabled, false}, {"http.host", app.HTTP.Host, "0.0.0.0"}, {"http.port", app.HTTP.Port, 9090},
		{"jwt.secret", app.JWT.Secret, envs["JWT_SECRET"]}, {"jwt.expires", app.JWT.ExpiresIn, 60}, {"jwt.refresh", app.JWT.RefreshExpiresIn, 120},
		{"log.enabled", app.Logging.Enabled, true}, {"log.level", app.Logging.Level, "debug"}, {"log.path", app.Logging.FilePath, "/tmp/env.log"},
		{"db.driver", app.Database.Driver, "postgres"}, {"db.automigrate", *app.Database.AutoMigrate, false},
		{"mysql.host", app.Database.MySQL.Host, "mysql-env"}, {"mysql.port", app.Database.MySQL.Port, 3307},
		{"mysql.charset", app.Database.MySQL.Charset, "utf8mb4"},
		{"pg.host", app.Database.Postgres.Host, "pg-env"}, {"pg.sslmode", app.Database.Postgres.SSLMode, "require"},
		{"cache.driver", app.Cache.Driver, "redis"}, {"cache.file", app.Cache.File.Path, "/tmp/env-cache"},
		{"redis.host", app.Cache.Redis.Host, "redis-env"}, {"redis.port", app.Cache.Redis.Port, 6380}, {"redis.db", app.Cache.Redis.DB, 2},
		{"feature.codegen", app.Features.CodeGenEnabled, true}, {"feature.swagger", app.Features.SwaggerEnabled, true},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("%s = %v, want %v", c.name, c.got, c.want)
		}
	}
	if len(app.HTTP.TrustedProxies) != 2 || app.HTTP.TrustedProxies[0] != "127.0.0.1" || app.HTTP.TrustedProxies[1] != "10.0.0.0/8" {
		t.Fatalf("trusted proxies = %v", app.HTTP.TrustedProxies)
	}
	if app.JWT.AutoRefreshToken == nil || *app.JWT.AutoRefreshToken {
		t.Fatal("JWT_AUTO_REFRESH_TOKEN override failed")
	}
	if app.JWT.AutoRevokeToken == nil || *app.JWT.AutoRevokeToken {
		t.Fatal("JWT_AUTO_REVOKE_TOKEN override failed")
	}
}
