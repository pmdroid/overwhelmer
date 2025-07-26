package core

import (
	"context"
	"fmt"
	"github.com/pmdroid/overwhelmer/pkg/config"
	"time"
)

type Reporter interface {
	ReportProgress(ctx context.Context)
	Report() error
}

func CreateReporter(
	reporterType string,
	interval time.Duration,
	config *config.Config,
	metricsCollector *MetricsCollector,
) (Reporter, error) {
	switch reporterType {
	case "console":
		return NewConsoleReporter(interval, config, metricsCollector), nil
	case "tui":
		return NewTUIReporter(interval, config, metricsCollector), nil
	default:
		return nil, fmt.Errorf("unsupported reporter type: %s. Supported: console, tui", reporterType)
	}
}
