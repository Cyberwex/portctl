package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	assert.Equal(t, time.Second, cfg.Scan.Interval)
	assert.True(t, cfg.Guard.Notify)
	assert.True(t, cfg.Output.Color)
	assert.Equal(t, "table", cfg.Output.Format)
	assert.True(t, cfg.Kill.Confirm)
	assert.Equal(t, 5*time.Second, cfg.Kill.GracefulTimeout)
}

func TestLoad_MissingFile(t *testing.T) {
	cfg, err := Load("/tmp/nonexistent_portctl_config.yaml")
	require.NoError(t, err)
	// Should return defaults.
	assert.Equal(t, DefaultConfig().Output.Format, cfg.Output.Format)
}

func TestLoad_ValidConfig(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "config.yaml")

	yaml := `
scan:
  docker: true
  interval: 2s
guard:
  watch_ports: [3000, 8080]
  notify: false
output:
  format: json
  color: false
kill:
  confirm: false
  graceful_timeout: 10s
`
	require.NoError(t, os.WriteFile(path, []byte(yaml), 0o644))

	cfg, err := Load(path)
	require.NoError(t, err)
	assert.True(t, cfg.Scan.Docker)
	assert.Equal(t, 2*time.Second, cfg.Scan.Interval)
	assert.Equal(t, []uint16{3000, 8080}, cfg.Guard.WatchPorts)
	assert.False(t, cfg.Guard.Notify)
	assert.Equal(t, "json", cfg.Output.Format)
	assert.False(t, cfg.Output.Color)
	assert.False(t, cfg.Kill.Confirm)
	assert.Equal(t, 10*time.Second, cfg.Kill.GracefulTimeout)
}

func TestLoad_InvalidYAML(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "bad.yaml")

	require.NoError(t, os.WriteFile(path, []byte("{{{{not yaml}}}}"), 0o644))

	_, err := Load(path)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "parsing config")
}

func TestLoad_InvalidValues(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "bad.yaml")

	yaml := `
output:
  format: xml
`
	require.NoError(t, os.WriteFile(path, []byte(yaml), 0o644))

	_, err := Load(path)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid config")
}

func TestValidate_ValidConfig(t *testing.T) {
	cfg := DefaultConfig()
	assert.NoError(t, cfg.Validate())
}

func TestValidate_InvalidFormat(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Output.Format = "xml"
	err := cfg.Validate()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "format")
}

func TestValidate_NegativeInterval(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Scan.Interval = -1 * time.Second
	err := cfg.Validate()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "interval")
}

func TestValidate_NegativeTimeout(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Kill.GracefulTimeout = -1 * time.Second
	err := cfg.Validate()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "graceful_timeout")
}

func TestValidate_ZeroPort(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Guard.WatchPorts = []uint16{3000, 0, 8080}
	err := cfg.Validate()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "port 0")
}

func TestConfigDir_XDG(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/tmp/test-xdg")
	assert.Equal(t, "/tmp/test-xdg/portctl", Dir())
}

func TestConfigDir_Default(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "")
	dir := Dir()
	assert.Contains(t, dir, "portctl")
}

func TestWriteDefault_CreatesFile(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmpDir)

	err := WriteDefault()
	require.NoError(t, err)

	path := filepath.Join(tmpDir, "portctl", "config.yaml")
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Contains(t, string(data), "portctl configuration")
}

func TestWriteDefault_NoClobber(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmpDir)

	dir := filepath.Join(tmpDir, "portctl")
	require.NoError(t, os.MkdirAll(dir, 0o755))

	path := filepath.Join(dir, "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte("custom content"), 0o644))

	err := WriteDefault()
	require.NoError(t, err)

	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "custom content", string(data), "existing config should not be overwritten")
}

func TestLoad_PartialConfig(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "partial.yaml")

	// Only set one field — rest should be defaults.
	yaml := `
guard:
  notify: false
`
	require.NoError(t, os.WriteFile(path, []byte(yaml), 0o644))

	cfg, err := Load(path)
	require.NoError(t, err)
	assert.False(t, cfg.Guard.Notify)
	// Other fields should retain defaults.
	assert.Equal(t, "table", cfg.Output.Format)
}
