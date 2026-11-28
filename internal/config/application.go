package config

type Application struct {
	Mode     string   `yaml:"mode"`
	Name     string   `yaml:"name"`
	HTTP     HTTP     `yaml:"http"`
	JWT      JWT      `yaml:"jwt"`
	Logging  Logging  `yaml:"logging"`
	Database Database `yaml:"database"`
	Cache    Cache    `yaml:"cache"`
	Features Features `yaml:"features"`
}

// Features 高风险/开发辅助功能的开关，默认关闭。
type Features struct {
	CodeGenEnabled bool `yaml:"code_gen_enabled"`
	SwaggerEnabled bool `yaml:"swagger_enabled"`
}
