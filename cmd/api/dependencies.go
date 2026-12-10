package main

import (
	"context"
	"errors"

	zctracer "github.com/alexferl/zerohttp-contrib/middleware/tracer/otel"

	"github.com/alexferl/zerohttp-starter/internal/api"
	"github.com/alexferl/zerohttp-starter/internal/config"
)

// newDependencies wires the optional OpenTelemetry tracer. Without
// APP_TRACER_ENABLED it stays nil and the server runs without tracing.
func newDependencies(ctx context.Context, cfg config.Config) (api.Options, func() error, error) {
	opts := api.Options{}
	var closers []func() error

	closeAll := func() error {
		errs := make([]error, 0, len(closers))
		for _, closer := range closers {
			errs = append(errs, closer())
		}
		return errors.Join(errs...)
	}

	if cfg.Tracer.Enabled {
		tracerImpl, shutdown, err := zctracer.NewGRPCDefault(
			ctx, cfg.Tracer.ServiceName, cfg.Tracer.Endpoint, cfg.Tracer.Insecure,
		)
		if err != nil {
			_ = closeAll()
			return api.Options{}, nil, err
		}
		opts.Tracer = tracerImpl
		closers = append(closers, func() error {
			shutdown()
			return nil
		})
	}

	if len(closers) == 0 {
		return opts, nil, nil
	}
	return opts, closeAll, nil
}
