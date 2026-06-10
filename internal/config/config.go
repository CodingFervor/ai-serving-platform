package config

import (
	"fmt"
	"os"
	"gopkg.in/yaml.v3"
)

type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	Redis    RedisConfig    `yaml:"redis"`
	JWT      JWTConfig      `yaml:"jwt"`
	AI       AIConfig       `yaml:"ai"`
}

type ServerConfig struct { Port int; Mode string }
type DatabaseConfig struct { Host, User, Password, DBName, SSLMode string; Port int }
func (d DatabaseConfig) DSN() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s", d.Host, d.Port, d.User, d.Password, d.DBName, d.SSLMode)
}
type RedisConfig struct { Host, Password string; Port, DB int }
func (r RedisConfig) Addr() string { return fmt.Sprintf("%s:%d", r.Host, r.Port) }
type JWTConfig struct { Secret string; ExpireHours int }
type AIConfig struct {
	ModelDir               string `yaml:"model_dir"`
	MaxConcurrentRequests  int    `yaml:"max_concurrent_requests"`
	DefaultTimeout         int    `yaml:"default_timeout"`
	GPUEnabled             bool   `yaml:"gpu_enabled"`
	InferenceBatchSize     int    `yaml:"inference_batch_size"`
	MaxModelMemoryMB       int    `yaml:"max_model_memory_mb"`
	CacheEnabled           bool   `yaml:"cache_enabled"`
	CacheTTL               int    `yaml:"cache_ttl"`
	RateLimitPerSecond     int    `yaml:"rate_limit_per_second"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil { return nil, err }
	cfg := &Config{}
	if err := yaml.Unmarshal(data, cfg); err != nil { return nil, err }
	return cfg, nil
}
