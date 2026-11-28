package config

type HTTP struct {
	// Enabled 表示是否启用 http 服务。
	Enabled bool   `yaml:"enabled"`
	Host    string `yaml:"host"`
	Port    int    `yaml:"port"`
	// TrustedProxies 允许透传 X-Forwarded-* 的代理地址或 CIDR。空列表表示不信任任何代理。
	TrustedProxies []string `yaml:"trusted_proxies"`
}
