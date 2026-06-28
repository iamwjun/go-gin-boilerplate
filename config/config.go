package config

import (
	"os"

	"github.com/goccy/go-yaml"
)

type Config struct {
	Database DatabaseConfig `yaml:"database"`
	Redis    RedisConfig    `yaml:"redis"`
	Security SecurityConfig `yaml:"security"`
}

type DatabaseConfig struct {
	Driver       string `yaml:"driver"`
	Source       string `yaml:"source"`
	MaxIdleConns int    `yaml:"max_idle_conns"`
	MaxOpenConns int    `yaml:"max_open_conns"`
}

type RedisConfig struct {
	Addr     string `yaml:"addr"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}

type SecurityConfig struct {
	JWTSecret        string `yaml:"jwt_secret"`
	AllowMockSMSCode *bool  `yaml:"allow_mock_sms_code"`
}

func (c SecurityConfig) MockSMSCodeEnabled() bool {
	return c.AllowMockSMSCode != nil && *c.AllowMockSMSCode
}

func Load(path string, overridePaths ...string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	for _, overridePath := range overridePaths {
		override, err := loadOptional(overridePath)
		if err != nil {
			return nil, err
		}
		if override == nil {
			continue
		}
		merge(&cfg, override)
	}
	return &cfg, nil
}

func loadOptional(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func merge(dst, src *Config) {
	if src.Database.Driver != "" {
		dst.Database.Driver = src.Database.Driver
	}
	if src.Database.Source != "" {
		dst.Database.Source = src.Database.Source
	}
	if src.Database.MaxIdleConns != 0 {
		dst.Database.MaxIdleConns = src.Database.MaxIdleConns
	}
	if src.Database.MaxOpenConns != 0 {
		dst.Database.MaxOpenConns = src.Database.MaxOpenConns
	}
	if src.Redis.Addr != "" {
		dst.Redis.Addr = src.Redis.Addr
	}
	if src.Redis.Password != "" {
		dst.Redis.Password = src.Redis.Password
	}
	if src.Redis.DB != 0 {
		dst.Redis.DB = src.Redis.DB
	}
	if src.Security.JWTSecret != "" {
		dst.Security.JWTSecret = src.Security.JWTSecret
	}
	if src.Security.AllowMockSMSCode != nil {
		dst.Security.AllowMockSMSCode = src.Security.AllowMockSMSCode
	}
}
