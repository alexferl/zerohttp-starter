// Package config loads starter configuration from a TOML file, environment
// variables, and command-line flags.
package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

// Config holds the server configuration.
type Config struct {
	// Addr is the address the HTTP server listens on.
	Addr string

	// CompressEnabled registers the response compression middleware. Disable it
	// when a reverse proxy or load balancer in front of the app already
	// compresses responses.
	CompressEnabled bool

	// MetricsEnabled enables Prometheus metrics. When enabled, an additional
	// listener on MetricsAddr serves /metrics.
	MetricsEnabled bool

	// MetricsAddr is the address for the dedicated metrics listener.
	MetricsAddr string

	// TracerEnabled enables OpenTelemetry tracing exported over OTLP/gRPC.
	TracerEnabled bool

	// TracerServiceName is the service.name reported to the tracing backend.
	TracerServiceName string

	// TracerEndpoint is the OTLP/gRPC collector address.
	TracerEndpoint string

	// TracerInsecure disables TLS for the OTLP/gRPC connection.
	TracerInsecure bool

	// PprofEnabled exposes the Go runtime profiling endpoints under
	// /debug/pprof.
	PprofEnabled bool
}

// AppName is the application name. Change it here when renaming the app; it
// drives the environment prefix, config search paths, tracing service name,
// and OpenAPI title.
const AppName = "app"

// Defaults.
const (
	DefaultAddr              = ":8080"
	DefaultMetricsAddr       = "localhost:9090"
	DefaultTracerServiceName = AppName
	DefaultTracerEndpoint    = "localhost:4317"
)

// envPrefix prefixes the environment variables derived from the config keys.
// Nested keys use underscores, so server.addr reads APP_SERVER_ADDR.
var envPrefix = strings.ToUpper(AppName)

// ErrHelp is returned by Load when the user passes --help or -h.
var ErrHelp = pflag.ErrHelp

// Load reads configuration from a TOML file, environment variables, and
// command-line flags, in that order of increasing priority.
//
// The config file is selected by --config, then APP_CONFIG, then
// a config.toml found in ., /etc/app/, or
// $HOME/.config/app.
func Load() (Config, error) {
	fs := pflag.NewFlagSet(AppName, pflag.ContinueOnError)
	configPath := fs.String("config", "", "path to config file (default: ./config.toml)")
	addr := fs.String("addr", DefaultAddr, "HTTP server address")
	compressEnabled := fs.Bool("compress-enabled", true, "compress responses")
	metricsEnabled := fs.Bool("metrics-enabled", true, "enable Prometheus metrics")
	metricsAddr := fs.String("metrics-addr", DefaultMetricsAddr, "metrics listener address")
	tracerEnabled := fs.Bool("tracer-enabled", false, "enable OpenTelemetry tracing")
	tracerServiceName := fs.String("tracer-service-name", DefaultTracerServiceName, "OpenTelemetry service name")
	tracerEndpoint := fs.String("tracer-endpoint", DefaultTracerEndpoint, "OTLP/gRPC collector address")
	tracerInsecure := fs.Bool("tracer-insecure", false, "disable TLS for OTLP/gRPC")
	pprofEnabled := fs.Bool("pprof-enabled", false, "expose /debug/pprof")

	if err := fs.Parse(os.Args[1:]); err != nil {
		return Config{}, fmt.Errorf("parse flags: %w", err)
	}

	path := *configPath
	if path == "" {
		path = os.Getenv(envPrefix + "_CONFIG")
	}

	v := viper.New()
	v.SetConfigType("toml")
	v.SetEnvPrefix(envPrefix)
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()
	v.SetDefault("server.addr", DefaultAddr)
	v.SetDefault("metrics.addr", DefaultMetricsAddr)
	v.SetDefault("tracer.service_name", DefaultTracerServiceName)
	v.SetDefault("tracer.endpoint", DefaultTracerEndpoint)

	if path != "" {
		if ext := strings.ToLower(filepath.Ext(path)); ext != ".toml" {
			return Config{}, fmt.Errorf("config file %q must have a .toml extension", path)
		}
		v.SetConfigFile(path)
		if err := v.ReadInConfig(); err != nil {
			return Config{}, fmt.Errorf("read config file %q: %w", path, err)
		}
	} else {
		v.SetConfigName("config")
		v.AddConfigPath(".")
		v.AddConfigPath("/etc/" + AppName + "/")
		v.AddConfigPath("$HOME/.config/" + AppName)
		if err := v.ReadInConfig(); err != nil {
			if _, ok := errors.AsType[viper.ConfigFileNotFoundError](err); !ok {
				return Config{}, fmt.Errorf("read config file: %w", err)
			}
		}
	}

	cfg := Config{
		Addr:              v.GetString("server.addr"),
		MetricsAddr:       v.GetString("metrics.addr"),
		TracerServiceName: v.GetString("tracer.service_name"),
		TracerEndpoint:    v.GetString("tracer.endpoint"),
	}
	if fs.Changed("addr") {
		cfg.Addr = *addr
	}
	if fs.Changed("metrics-addr") {
		cfg.MetricsAddr = *metricsAddr
	}
	if fs.Changed("tracer-service-name") {
		cfg.TracerServiceName = *tracerServiceName
	}
	if fs.Changed("tracer-endpoint") {
		cfg.TracerEndpoint = *tracerEndpoint
	}

	var err error
	if cfg.CompressEnabled, err = boolSetting(v, "server.compress_enabled", true); err != nil {
		return Config{}, err
	}
	if fs.Changed("compress-enabled") {
		cfg.CompressEnabled = *compressEnabled
	}

	if cfg.MetricsEnabled, err = boolSetting(v, "metrics.enabled", true); err != nil {
		return Config{}, err
	}
	if fs.Changed("metrics-enabled") {
		cfg.MetricsEnabled = *metricsEnabled
	}

	if cfg.TracerEnabled, err = boolSetting(v, "tracer.enabled", false); err != nil {
		return Config{}, err
	}
	if fs.Changed("tracer-enabled") {
		cfg.TracerEnabled = *tracerEnabled
	}

	if cfg.TracerInsecure, err = boolSetting(v, "tracer.insecure", false); err != nil {
		return Config{}, err
	}
	if fs.Changed("tracer-insecure") {
		cfg.TracerInsecure = *tracerInsecure
	}

	if cfg.PprofEnabled, err = boolSetting(v, "pprof.enabled", false); err != nil {
		return Config{}, err
	}
	if fs.Changed("pprof-enabled") {
		cfg.PprofEnabled = *pprofEnabled
	}

	return cfg, nil
}

// boolSetting reads an optional boolean setting. It returns fallback when the
// key is absent, and validates values coming from the environment.
func boolSetting(v *viper.Viper, key string, fallback bool) (bool, error) {
	if !v.IsSet(key) {
		return fallback, nil
	}
	b, err := strconv.ParseBool(v.GetString(key))
	if err != nil {
		return false, fmt.Errorf("%s: %w", key, err)
	}
	return b, nil
}
