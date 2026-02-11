package config

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Gateway  GatewayConfig   `yaml:"gateway"`
	Services []ServiceConfig `yaml:"services"`
}

type GatewayConfig struct {
	Port int `yaml:"port"`
}

type ServiceConfig struct {
	Name string `yaml:"name"`
	Path string `yaml:"path"`
	URL  string `yaml:"url"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	applyEnvOverrides(&cfg)

	if err := validate(&cfg); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return &cfg, nil
}

func applyEnvOverrides(cfg *Config) {
	if port := os.Getenv("GATEWAY_PORT"); port != "" {
		fmt.Sscanf(port, "%d", &cfg.Gateway.Port)
	}

	for i := range cfg.Services {
		prefix := fmt.Sprintf("GATEWAY_SERVICE_%d_", i+1)
		if url := os.Getenv(prefix + "URL"); url != "" {
			cfg.Services[i].URL = url
		}
		if path := os.Getenv(prefix + "PATH"); path != "" {
			cfg.Services[i].Path = path
		}
	}
}

func validate(cfg *Config) error {
	if cfg.Gateway.Port <= 0 || cfg.Gateway.Port > 65535 {
		return fmt.Errorf("invalid gateway port: %d", cfg.Gateway.Port)
	}

	for i, svc := range cfg.Services {
		if svc.Name == "" {
			return fmt.Errorf("service %d: name is required", i+1)
		}
		if !strings.HasPrefix(svc.Path, "/") {
			return fmt.Errorf("service %s: path must start with /", svc.Name)
		}
		if svc.URL == "" {
			return fmt.Errorf("service %s: url is required", svc.Name)
		}
	}

	return nil
}
