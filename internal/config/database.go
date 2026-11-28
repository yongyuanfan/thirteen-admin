package config

// Database 数据库配置，通过 driver 选择具体驱动。
type Database struct {
	Driver      string   `yaml:"driver"`
	AutoMigrate *bool    `yaml:"auto_migrate"` // 启动时自动迁移；生产可关闭后使用 migrate 命令
	MySQL       MySQL    `yaml:"mysql"`
	Postgres    Postgres `yaml:"postgres"`
}

type MySQL struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	Database string `yaml:"database"`
	Charset  string `yaml:"charset"`
}

type Postgres struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	Database string `yaml:"database"`
	SSLMode  string `yaml:"sslmode"`
}
