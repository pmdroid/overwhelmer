package core

import (
	"context"
	"github.com/pmdroid/overwhelmer/pkg/config"
	"github.com/rs/zerolog/log"
	"time"
)

type Engine struct {
	config *config.Config
	plugin LoadTester

	data             []byte
	metricsCollector *MetricsCollector
	stopChan         chan struct{}
	resultChan       chan *Result
	reporter         Reporter
	rateLimiter      *RateLimiter
}

func NewEngine(
	cfg *config.Config,
	plugin LoadTester,
	data []byte,
	metricsCollector *MetricsCollector,
	reporter Reporter,
) *Engine {
	log.Debug().
		Str("plugin", cfg.Plugin).
		Int("concurrency", cfg.Concurrency).
		Dur("duration", cfg.Duration).
		Msg("Creating new load test engine")

	var rateLimiter *RateLimiter
	if cfg.RequestsPerSec > 0 {
		rateLimiter = NewRateLimiter(cfg.RequestsPerSec)
	}

	return &Engine{
		config:           cfg,
		plugin:           plugin,
		data:             data,
		reporter:         reporter,
		rateLimiter:      rateLimiter,
		metricsCollector: metricsCollector,
		stopChan:         make(chan struct{}),
		resultChan:       make(chan *Result),
	}
}

func (e *Engine) Run(ctx context.Context) error {
	testCtx, cancel := context.WithTimeout(ctx, e.config.Duration)
	defer cancel()

	go e.collectMetrics()
	go e.reporter.ReportProgress(testCtx)

	if e.rateLimiter != nil {
		e.rateLimiter.Start()
		defer e.rateLimiter.Stop()
	}

	log.
		Info().
		Str("name", e.config.Name).
		Int("concurrency", e.config.Concurrency).
		Msg("Load test started")

	for i := 0; i < e.config.Concurrency; i++ {
		go func(workerID int) {
			e.worker(testCtx, workerID)
		}(i)
	}

	select {
	case <-testCtx.Done():
		log.
			Info().
			Str("name", e.config.Name).
			Msg("Load test completed")
	}

	return nil
}

func (e *Engine) worker(ctx context.Context, workerID int) {
	log.
		Trace().
		Int("worker_id", workerID).
		Msg("Worker started")

	defer log.
		Trace().
		Int("worker_id", workerID).
		Msg("Worker finished")

	for {
		select {
		case <-ctx.Done():
			return
		default:
			if e.rateLimiter != nil {
				if err := e.rateLimiter.Wait(ctx); err != nil {
					return
				}
			}

			start := time.Now()
			result, err := e.plugin.Execute(ctx, e.data, workerID)
			if err != nil {
				log.Error().
					Err(err).
					Int("worker_id", workerID).
					Msg("Error executing plugin")

				e.resultChan <- result
			}

			if result != nil && result.Success {
				duration := time.Since(start)
				result.Duration = duration
			}

			select {
			case e.resultChan <- result:
			}
		}
	}
}

func (e *Engine) collectMetrics() {
	log.Trace().Msg("Metrics collector started")
	defer log.Trace().Msg("Metrics collector stopped")

	for {
		select {
		case result := <-e.resultChan:
			e.metricsCollector.Record(result)
		case <-e.stopChan:
			return
		}
	}
}
