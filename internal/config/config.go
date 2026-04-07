// Package config provides configuration loading for portctl.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"
)

// Config is the top-level configuration for portctl.
type Config struct {
	Output OutputConfig `yaml:"output"`
	Guard  GuardConfig  `yaml:"guard"`
	Scan   ScanConfig   `yaml:"scan"`
	Kill   KillConfig   `yaml:"kill"`
}

// ScanConfig configures the scan command.
type ScanConfig struct {
	Interval time.Duration `yaml:"interval"`
	Docker   bool          `yaml:"docker"`
}

// GuardConfig configures the guard daemon.
type GuardConfig struct {
	LogFile    string   `yaml:"log_file"`
	WatchPorts []uint16 `yaml:"watch_ports"`
	Notify     bool     `yaml:"notify"`
	Enabled    bool     `yaml:"enabled"`
}

// OutputConfig configures output formatting.
type OutputConfig struct {
	Format string `yaml:"format"`
	Color  bool   `yaml:"color"`
}

// KillConfig configures kill behavior.
type KillConfig struct {
	GracefulTimeout time.Duration `yaml:"graceful_timeout"`
	Confirm         bool          `yaml:"confirm"`
}

// DefaultConfig returns a Config with sensible defaults.
func DefaultConfig() Config {
	return Config{
		Scan: ScanConfig{
			Interval: time.Second,
		},
		Guard: GuardConfig{
			WatchPorts: nil,
			Notify:     true,
			LogFile:    filepath.Join(Dir(), "guard.log"),
		},
		Output: OutputConfig{
			Color:  true,
			Format: "table",
		},
		Kill: KillConfig{
			Confirm:         true,
			GracefulTimeout: 5 * time.Second,
		},
	}
}

// Dir returns the portctl configuration directory.
func Dir() string {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "portctl")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".", ".config", "portctl")
	}
	return filepath.Join(home, ".config", "portctl")
}

// Path returns the default config file path.
func Path() string {
	return filepath.Join(Dir(), "config.yaml")
}

// Load reads the config from the given path, falling back to defaults for
// missing fields. Returns the default config if the file does not exist.
func Load(path string) (Config, error) {
	cfg := DefaultConfig()

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return cfg, fmt.Errorf("reading config %s: %w", path, err)
	}

	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return DefaultConfig(), fmt.Errorf("parsing config %s: %w", path, err)
	}

	if err := cfg.Validate(); err != nil {
		return DefaultConfig(), fmt.Errorf("invalid config: %w", err)
	}

	return cfg, nil
}

// EnsureDir creates the config directory if it does not exist.
func EnsureDir() error {
	return os.MkdirAll(Dir(), 0o755)
}

// WriteDefault writes the default config to the standard path if no config exists.
func WriteDefault() error {
	path := Path()
	if _, err := os.Stat(path); err == nil {
		return nil // Already exists.
	}
	if err := EnsureDir(); err != nil {
		return fmt.Errorf("creating config directory: %w", err)
	}

	cfg := DefaultConfig()
	data, err := yaml.Marshal(&cfg)
	if err != nil {
		return fmt.Errorf("marshaling default config: %w", err)
	}

	header := []byte("# portctl configuration\n# See: https://github.com/Cyberwex/portctl\n\n")
	return os.WriteFile(path, append(header, data...), 0o644)
}

// Validate checks that config values are within acceptable bounds.
func (c *Config) Validate() error {
	if c.Scan.Interval < 0 {
		return fmt.Errorf("scan.interval must be positive, got %s", c.Scan.Interval)
	}
	if c.Kill.GracefulTimeout < 0 {
		return fmt.Errorf("kill.graceful_timeout must be positive, got %s", c.Kill.GracefulTimeout)
	}
	switch c.Output.Format {
	case "", "table", "json", "plain":
		// Valid.
	default:
		return fmt.Errorf("output.format must be table, json, or plain, got %q", c.Output.Format)
	}
	for _, p := range c.Guard.WatchPorts {
		if p == 0 {
			return fmt.Errorf("guard.watch_ports contains invalid port 0")
		}
	}
	return nil
}
