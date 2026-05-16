package config

type Defaults struct {
	Port            int    `yaml:"port"`
	MaxConnections  int    `yaml:"max_connections"`
	RequestTimeout  string `yaml:"request_timeout"`
	LogLevel        string `yaml:"log_level"`
	MaxRequestBody  int64  `yaml:"max_request_body"`
	RateLimit       int    `yaml:"rate_limit"`
	CacheSize       int    `yaml:"cache_size"`
	CacheTTL        string `yaml:"cache_ttl"`
}

func DefaultConfig() Defaults {
	return Defaults{
		Port:            8080,
		MaxConnections:  100,
		RequestTimeout:  "30s",
		LogLevel:        "info",
		MaxRequestBody:  1048576,
		RateLimit:       100,
		CacheSize:       1000,
		CacheTTL:        "5m",
	}
}

func MergeDefaults(cfg *Config) {
	defaults := DefaultConfig()
	if cfg.Port == 0 {
		cfg.Port = defaults.Port
	}
	if cfg.MaxConnections == 0 {
		cfg.MaxConnections = defaults.MaxConnections
	}
	if cfg.RequestTimeout == "" {
		cfg.RequestTimeout = defaults.RequestTimeout
	}
	if cfg.LogLevel == "" {
		cfg.LogLevel = defaults.LogLevel
	}
}
