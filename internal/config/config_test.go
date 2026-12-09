package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// isolate runs the test in a temporary working directory and HOME so no
// developer config file is picked up, and clears variables that influence
// Load.
func isolate(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Chdir(dir)
	t.Setenv("HOME", dir)

	for _, key := range []string{
		"CONFIG",
		"SERVER_ADDR", "SERVER_COMPRESS_ENABLED",
		"METRICS_ENABLED", "METRICS_ADDR",
		"TRACER_ENABLED", "TRACER_SERVICE_NAME", "TRACER_ENDPOINT",
		"TRACER_INSECURE", "PPROF_ENABLED",
	} {
		t.Setenv(envName(key), "")
	}

	return dir
}

// envName returns the environment variable name for a config key suffix.
func envName(key string) string {
	return envPrefix + "_" + key
}

// withArgs replaces os.Args so Load only sees the given flags instead of the
// test binary's flags.
func withArgs(t *testing.T, flags ...string) {
	t.Helper()
	old := os.Args
	t.Cleanup(func() { os.Args = old })
	os.Args = append([]string{AppName}, flags...)
}

func writeConfig(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	return path
}

func TestLoadDefaults(t *testing.T) {
	isolate(t)
	withArgs(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.Addr != DefaultAddr {
		t.Errorf("Addr = %q, want %q", cfg.Addr, DefaultAddr)
	}
	if cfg.MetricsAddr != DefaultMetricsAddr {
		t.Errorf("MetricsAddr = %q, want %q", cfg.MetricsAddr, DefaultMetricsAddr)
	}
	if cfg.TracerServiceName != DefaultTracerServiceName {
		t.Errorf("TracerServiceName = %q, want %q", cfg.TracerServiceName, DefaultTracerServiceName)
	}
	if cfg.TracerEndpoint != DefaultTracerEndpoint {
		t.Errorf("TracerEndpoint = %q, want %q", cfg.TracerEndpoint, DefaultTracerEndpoint)
	}
	if !cfg.CompressEnabled || !cfg.MetricsEnabled {
		t.Errorf("CompressEnabled = %t, MetricsEnabled = %t, want both true", cfg.CompressEnabled, cfg.MetricsEnabled)
	}
	if cfg.TracerEnabled || cfg.TracerInsecure || cfg.PprofEnabled {
		t.Errorf("TracerEnabled = %t, TracerInsecure = %t, PprofEnabled = %t, want all false",
			cfg.TracerEnabled, cfg.TracerInsecure, cfg.PprofEnabled)
	}
}

func TestLoadFile(t *testing.T) {
	dir := isolate(t)
	writeConfig(t, dir, "config.toml", `
[server]
addr = "127.0.0.1:7777"
compress_enabled = false

[metrics]
enabled = false
addr = "127.0.0.1:9091"

[tracer]
enabled = true
service_name = "widgets-api"
endpoint = "collector:4317"
insecure = true

[pprof]
enabled = true
`)
	withArgs(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.Addr != "127.0.0.1:7777" {
		t.Errorf("Addr = %q", cfg.Addr)
	}
	if cfg.CompressEnabled || cfg.MetricsEnabled {
		t.Errorf("CompressEnabled = %t, MetricsEnabled = %t, want both false", cfg.CompressEnabled, cfg.MetricsEnabled)
	}
	if cfg.MetricsAddr != "127.0.0.1:9091" {
		t.Errorf("MetricsAddr = %q", cfg.MetricsAddr)
	}
	if !cfg.TracerEnabled || !cfg.TracerInsecure ||
		cfg.TracerServiceName != "widgets-api" || cfg.TracerEndpoint != "collector:4317" {
		t.Errorf("tracer config = %+v", cfg)
	}
	if !cfg.PprofEnabled {
		t.Error("PprofEnabled = false, want true")
	}
}

func TestLoadFileFromHomeConfig(t *testing.T) {
	dir := isolate(t)
	homeConfig := filepath.Join(dir, ".config", AppName)
	if err := os.MkdirAll(homeConfig, 0o700); err != nil {
		t.Fatalf("create home config dir: %v", err)
	}
	writeConfig(t, homeConfig, "config.toml", "[server]\naddr = \"127.0.0.1:4444\"\n")
	withArgs(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Addr != "127.0.0.1:4444" {
		t.Errorf("Addr = %q", cfg.Addr)
	}
}

func TestLoadExplicitFileFromFlag(t *testing.T) {
	dir := isolate(t)
	path := writeConfig(t, dir, "custom.toml", "[server]\naddr = \"127.0.0.1:6666\"\n")
	withArgs(t, "--config", path)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Addr != "127.0.0.1:6666" {
		t.Errorf("Addr = %q", cfg.Addr)
	}
}

func TestLoadExplicitFileFromEnv(t *testing.T) {
	dir := isolate(t)
	path := writeConfig(t, dir, "custom.toml", "[server]\naddr = \"127.0.0.1:5555\"\n")
	t.Setenv(envName("CONFIG"), path)
	withArgs(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Addr != "127.0.0.1:5555" {
		t.Errorf("Addr = %q", cfg.Addr)
	}
}

func TestLoadEnvOverridesFile(t *testing.T) {
	dir := isolate(t)
	writeConfig(t, dir, "config.toml", `
[server]
addr = "127.0.0.1:7777"
compress_enabled = false
`)
	t.Setenv(envName("SERVER_ADDR"), "127.0.0.1:9999")
	t.Setenv(envName("SERVER_COMPRESS_ENABLED"), "true")
	withArgs(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Addr != "127.0.0.1:9999" {
		t.Errorf("Addr = %q, want env value", cfg.Addr)
	}
	if !cfg.CompressEnabled {
		t.Error("CompressEnabled = false, want env value true")
	}
}

func TestLoadFlagsOverrideEnvAndFile(t *testing.T) {
	dir := isolate(t)
	writeConfig(t, dir, "config.toml", `
[server]
addr = "127.0.0.1:7777"

[metrics]
enabled = false
addr = "127.0.0.1:9091"

[tracer]
enabled = false
service_name = "file-service"
endpoint = "file:4317"
insecure = false

[pprof]
enabled = false
`)
	t.Setenv(envName("SERVER_ADDR"), "127.0.0.1:9999")
	t.Setenv(envName("METRICS_ADDR"), "127.0.0.1:9998")
	t.Setenv(envName("TRACER_SERVICE_NAME"), "env-service")
	t.Setenv(envName("TRACER_ENDPOINT"), "env:4317")
	t.Setenv(envName("PPROF_ENABLED"), "true")
	withArgs(t,
		"--addr", "127.0.0.1:4444",
		"--metrics-enabled=true",
		"--metrics-addr", "127.0.0.1:4445",
		"--tracer-enabled=true",
		"--tracer-service-name", "flag-service",
		"--tracer-endpoint", "flag:4317",
		"--tracer-insecure=true",
		"--pprof-enabled=false",
	)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.Addr != "127.0.0.1:4444" {
		t.Errorf("Addr = %q, want flag value", cfg.Addr)
	}
	if !cfg.MetricsEnabled {
		t.Error("MetricsEnabled = false, want flag value true")
	}
	if cfg.MetricsAddr != "127.0.0.1:4445" {
		t.Errorf("MetricsAddr = %q, want flag value", cfg.MetricsAddr)
	}
	if !cfg.TracerEnabled || !cfg.TracerInsecure ||
		cfg.TracerServiceName != "flag-service" || cfg.TracerEndpoint != "flag:4317" {
		t.Errorf("tracer config = %+v", cfg)
	}
	if cfg.PprofEnabled {
		t.Error("PprofEnabled = true, want flag value false")
	}
}

func TestLoadHelp(t *testing.T) {
	isolate(t)
	withArgs(t, "--help")

	_, err := Load()
	if !errors.Is(err, ErrHelp) {
		t.Fatalf("Load error = %v, want ErrHelp", err)
	}
}

func TestLoadRejectsInvalidBool(t *testing.T) {
	isolate(t)
	t.Setenv(envName("METRICS_ENABLED"), "not-a-bool")
	withArgs(t)

	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "metrics.enabled") {
		t.Fatalf("Load error = %v, want metrics.enabled parse error", err)
	}
}

func TestLoadRejectsNonTOMLFile(t *testing.T) {
	isolate(t)
	withArgs(t, "--config", "config.json")

	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), ".toml") {
		t.Fatalf("Load error = %v, want .toml extension error", err)
	}
}

func TestLoadRejectsMissingExplicitFile(t *testing.T) {
	dir := isolate(t)
	withArgs(t, "--config", filepath.Join(dir, "missing.toml"))

	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "read config file") {
		t.Fatalf("Load error = %v, want read error", err)
	}
}
