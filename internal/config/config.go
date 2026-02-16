package config

import (
	"fmt"
	"os"
	"sync"
	"time"

	"gopkg.in/yaml.v3"
)

// LimitRule defines rate limit for a scope (e.g. per-IP or per-API-key).
type LimitRule struct {
	RequestsPerSecond float64 `yaml:"rps"`
	Burst            int     `yaml:"burst"`
}

// Config is the root configuration.
type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Limits   LimitsConfig   `yaml:"limits"`
	Limiter  string         `yaml:"limiter"` // "token_bucket" or "sliding_window"
	FilePath string         `yaml:"-"`
	mu       sync.RWMutex
}

type ServerConfig struct {
	Port         int           `yaml:"port"`
	ReadTimeout  time.Duration `yaml:"read_timeout"`
	WriteTimeout time.Duration `yaml:"write_timeout"`
}

type LimitsConfig struct {
	Global   *LimitRule `yaml:"global,omitempty"`
	PerIP    *LimitRule `yaml:"per_ip,omitempty"`
	PerKey   *LimitRule `yaml:"per_key,omitempty"`
	Defaults LimitRule  `yaml:"defaults"`
}

// Load reads config from path and returns a Config. Safe for concurrent read.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	var c Config
	if err := yaml.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	c.FilePath = path
	return &c, nil
}

// Reload re-reads the config file and updates in place. Callers must use Access for reads.
func (c *Config) Reload() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	data, err := os.ReadFile(c.FilePath)
	if err != nil {
		return fmt.Errorf("reload config: %w", err)
	}
	var next Config
	if err := yaml.Unmarshal(data, &next); err != nil {
		return fmt.Errorf("reload parse: %w", err)
	}
	// Update only config fields; do not copy mu (copying a mutex is invalid).
	c.Server = next.Server
	c.Limits = next.Limits
	c.Limiter = next.Limiter
	return nil
}

// Access runs fn with a read lock on the config. Use for reading fields.
func (c *Config) Access(fn func(*Config)) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	fn(c)
}

// Port returns server port with default 8080.
func (c *Config) Port() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.Server.Port <= 0 {
		return 8080
	}
	return c.Server.Port
}

// LimiterType returns the limiter algorithm name.
func (c *Config) LimiterType() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.Limiter == "" {
		return "token_bucket"
	}
	return c.Limiter
}
