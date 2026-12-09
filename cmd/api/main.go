// Command api serves the zerohttp starter API.
package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/alexferl/zerohttp-starter/internal/api"
	"github.com/alexferl/zerohttp-starter/internal/config"
)

const shutdownTimeout = 10 * time.Second

func main() {
	cfg, err := config.Load()
	if err != nil {
		if errors.Is(err, config.ErrHelp) {
			return
		}
		log.Fatalf("config: %v", err)
	}

	opts, closeDeps, err := newDependencies(context.Background(), cfg)
	if err != nil {
		log.Fatalf("dependencies: %v", err)
	}

	if cfg.MetricsEnabled {
		log.Printf("metrics enabled on %s/metrics", cfg.MetricsAddr)
	}
	if cfg.TracerEnabled {
		log.Printf("tracing enabled (service=%s, OTLP/gRPC %s, insecure=%t)",
			cfg.TracerServiceName, cfg.TracerEndpoint, cfg.TracerInsecure)
	}

	app, err := api.New(cfg, opts)
	if err != nil {
		if closeDeps != nil {
			err = errors.Join(err, closeDeps())
		}
		log.Fatalf("api: %v", err)
	}

	startErr := make(chan error, 1)
	go func() { startErr <- app.Start() }()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

	var runErr error
	select {
	case runErr = <-startErr:
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		runErr = app.Shutdown(shutdownCtx)
		cancel()
	}
	stop()

	if closeDeps != nil {
		runErr = errors.Join(runErr, closeDeps())
	}
	if runErr != nil {
		log.Fatal(runErr)
	}
}
