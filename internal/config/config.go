package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

var (
	config *Config
)

// Config 全局配置
type Config struct {
	Application Application `yaml:"application"`
}

// Load 加载配置
func Load(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	// 支持 ${ENV_VAR} 占位符，避免把生产密钥写进配置文件。
	expanded := os.ExpandEnv(string(data))
	if err = yaml.Unmarshal([]byte(expanded), &config); err != nil {
		return err
	}

	applyDefaults(&config.Application)
	applyEnvOverrides(&config.Application)
	if err = validate(&config.Application); err != nil {
		return err
	}
	return nil
}

func applyDefaults(app *Application) {
	if strings.TrimSpace(app.Mode) == "" {
		app.Mode = "prod"
	}
	if strings.TrimSpace(app.Database.Driver) == "" {
		app.Database.Driver = "mysql"
	}
	if app.Database.AutoMigrate == nil {
		enabled := true
		app.Database.AutoMigrate = &enabled
	}
	if strings.TrimSpace(app.Cache.Driver) == "" {
		app.Cache.Driver = "file"
	}
	if strings.TrimSpace(app.Cache.File.Path) == "" {
		app.Cache.File.Path = "runtime/cache"
	}
	if strings.TrimSpace(app.Database.MySQL.Charset) == "" {
		app.Database.MySQL.Charset = "utf8mb4"
	}
}

// applyEnvOverrides 用环境变量覆盖敏感/部署相关配置，便于容器与密钥管理。
func applyEnvOverrides(app *Application) {
	setString := func(key string, target *string) {
		if v := strings.TrimSpace(os.Getenv(key)); v != "" {
			*target = v
		}
	}
	setInt := func(key string, target *int) {
		if v := strings.TrimSpace(os.Getenv(key)); v != "" {
			if n, err := strconv.Atoi(v); err == nil {
				*target = n
			}
		}
	}

	setString("APP_MODE", &app.Mode)
	setInt("HTTP_PORT", &app.HTTP.Port)
	setString("JWT_SECRET", &app.JWT.Secret)

	setString("MYSQL_HOST", &app.Database.MySQL.Host)
	setInt("MYSQL_PORT", &app.Database.MySQL.Port)
	setString("MYSQL_USER", &app.Database.MySQL.User)
	setString("MYSQL_PASSWORD", &app.Database.MySQL.Password)
	setString("MYSQL_DATABASE", &app.Database.MySQL.Database)

	setString("POSTGRES_HOST", &app.Database.Postgres.Host)
	setInt("POSTGRES_PORT", &app.Database.Postgres.Port)
	setString("POSTGRES_USER", &app.Database.Postgres.User)
	setString("POSTGRES_PASSWORD", &app.Database.Postgres.Password)
	setString("POSTGRES_DATABASE", &app.Database.Postgres.Database)

	setString("REDIS_HOST", &app.Cache.Redis.Host)
	setInt("REDIS_PORT", &app.Cache.Redis.Port)
	setString("REDIS_PASSWORD", &app.Cache.Redis.Password)
}

// validate 校验生产环境的关键配置，避免默认密钥/弱口令上线。
func validate(app *Application) error {
	if app.HTTP.Port <= 0 || app.HTTP.Port > 65535 {
		return fmt.Errorf("application.http.port 非法: %d", app.HTTP.Port)
	}
	if strings.TrimSpace(app.JWT.Secret) == "" {
		return fmt.Errorf("application.jwt.secret 不能为空")
	}
	if app.Mode == "dev" {
		return nil
	}
	secret := strings.TrimSpace(app.JWT.Secret)
	if secret == "your-jwt-secret" || secret == "local-test-jwt-secret" || len(secret) < 32 {
		return fmt.Errorf("生产环境 application.jwt.secret 必须通过环境变量注入且长度不少于 32 字节")
	}
	dbPassword := strings.TrimSpace(app.Database.MySQL.Password)
	if strings.EqualFold(app.Database.Driver, "postgres") {
		dbPassword = strings.TrimSpace(app.Database.Postgres.Password)
	}
	if dbPassword == "" || dbPassword == "123456" {
		return fmt.Errorf("生产环境数据库密码不能为空或使用默认值")
	}
	return nil
}

// GetApplication 获取应用配置
func GetApplication() *Application {
	return &config.Application
}
