package config

import "fmt"

func ValidateConfig(cfg *Config) error {
	if cfg.Server.HTTPPort < 1 || cfg.Server.HTTPPort > 65535 {
		return fmt.Errorf("invalid HTTP port: %d", cfg.Server.HTTPPort)
	}
	if cfg.Server.GRPCPort < 1 || cfg.Server.GRPCPort > 65535 {
		return fmt.Errorf("invalid gRPC port: %d", cfg.Server.GRPCPort)
	}
	if cfg.Database.MaxConnections < 1 {
		return fmt.Errorf("invalid max connections: %d", cfg.Database.MaxConnections)
	}
	if cfg.Security.RateLimitRequests <= 0 {
		return fmt.Errorf("invalid rate limit: %f", cfg.Security.RateLimitRequests)
	}
	return nil
}
