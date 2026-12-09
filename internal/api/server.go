package api

import (
	"context"
	"fmt"
	"net/http"
	"time"

	zh "github.com/alexferl/zerohttp"
	"github.com/alexferl/zerohttp/healthcheck"
	"github.com/alexferl/zerohttp/log"
	"github.com/alexferl/zerohttp/metrics"
	"github.com/alexferl/zerohttp/middleware/compress"
	"github.com/alexferl/zerohttp/middleware/requestbodysize"
	"github.com/alexferl/zerohttp/middleware/tracer"
	"github.com/alexferl/zerohttp/openapi"
	"github.com/alexferl/zerohttp/pprof"
	"github.com/alexferl/zerohttp/trace"

	"github.com/alexferl/zerohttp-starter/internal/config"
	"github.com/alexferl/zerohttp-starter/internal/store"
)

// Options supplies optional dependencies. Nil fields select in-process
// implementations, which is what tests and single-instance deployments use.
type Options struct {
	// DataStore persists widgets. Nil uses an in-memory store.
	DataStore store.Store

	// Tracer enables OpenTelemetry tracing when non-nil.
	Tracer trace.Tracer
}

// New builds the application server. It returns an error if the OpenAPI
// document cannot be collected from the registered routes.
func New(cfg config.Config, opts Options) (*zh.Server, error) {
	metricsAddr := cfg.Metrics.Addr
	if metricsAddr == "" {
		metricsAddr = config.DefaultMetricsAddr
	}

	appCfg := zh.Config{
		Addr: cfg.Server.Addr,
		Metrics: metrics.Config{
			Enabled:       new(cfg.Metrics.Enabled),
			Endpoint:      "/metrics",
			ServerAddr:    new(metricsAddr),
			ExcludedPaths: []string{"/livez", "/readyz", "/startupz"},
		},
	}
	if opts.Tracer != nil {
		appCfg.Tracer = tracer.Config{TracerField: opts.Tracer}
	}

	app := zh.New(appCfg)

	if cfg.Server.CompressEnabled {
		app.Use(compress.New())
	}
	// Cap request bodies before they reach a handler. JSON payloads in this
	// API are small; 1 MiB is the middleware default.
	app.Use(requestbodysize.New(requestbodysize.DefaultConfig))

	data := opts.DataStore
	if data == nil {
		data = store.NewMemory()
	}
	h := &Handler{Store: data}
	h.RegisterRoutes(app)

	// Kubernetes-style probes. Readiness pings the data store so a rolling
	// deploy does not route traffic to an instance that cannot serve it.
	healthcheck.New(app, healthcheck.Config{
		ReadinessHandler: func(w http.ResponseWriter, r *http.Request) error {
			ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
			defer cancel()

			if err := data.Ping(ctx); err != nil {
				return zh.NewProblemDetail(http.StatusServiceUnavailable, "Data store unavailable.")
			}
			return zh.Render.Text(w, http.StatusOK, "ok")
		},
	})

	// Optional runtime profiling. pprof's basic auth is on by default, and its
	// generated password is only available here, so log it.
	if cfg.Pprof.Enabled {
		pp := pprof.New(app, pprof.Config{})
		app.Logger().Info("pprof profiling enabled",
			log.F("endpoint", "/debug/pprof"),
			log.F("username", pp.Auth.Username),
			log.F("password", pp.Auth.Password),
		)
	}

	doc, err := openapi.Collect(app, openapi.Config{
		Info: openapi.Info{
			Title:       config.AppName,
			Description: "A minimal zerohttp API starter.",
			Version:     "1.0.0",
		},
		Tags: []openapi.Tag{
			{
				Name:        "widgets",
				Description: "Demo CRUD endpoints. Replace this domain with your own.",
			},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("collect openapi: %w", err)
	}
	app.GET("/api/openapi.json", doc.Handler())

	return app, nil
}
