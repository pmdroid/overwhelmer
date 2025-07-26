package core

import (
	"context"
	"github.com/pmdroid/overwhelmer/pkg/config"
	"time"
)

type TUIReporter struct {
	metricsCollector *MetricsCollector
	config           *config.Config
}

type tickMsg time.Time
type finishMsg struct{}

func NewTUIReporter(interval time.Duration, config *config.Config, metricsCollector *MetricsCollector) *TUIReporter {
	return &TUIReporter{
		config:           config,
		metricsCollector: metricsCollector,
	}
}

func (tr *TUIReporter) ReportProgress(ctx context.Context) {
}

func (tr *TUIReporter) Report() error {
	return nil
}
