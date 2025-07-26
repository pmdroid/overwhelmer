package core

import (
	"context"
	"fmt"
	"github.com/charmbracelet/lipgloss"
	"github.com/pmdroid/overwhelmer/pkg/config"
	"github.com/rs/zerolog/log"
	"time"
)

type ConsoleReporter struct {
	interval         time.Duration
	metricsCollector *MetricsCollector
	config           *config.Config
	startTime        time.Time
}

func NewConsoleReporter(interval time.Duration, config *config.Config, metricsCollector *MetricsCollector) *ConsoleReporter {
	return &ConsoleReporter{
		config:           config,
		interval:         interval,
		metricsCollector: metricsCollector,
		startTime:        time.Now(),
	}
}

func (cr *ConsoleReporter) ReportProgress(ctx context.Context) {
	ticker := time.NewTicker(cr.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			metrics := cr.metricsCollector.GetMetrics()
			if cr.config.Metrics.Reporter == "console" {
				cr.printFancyProgress(metrics)
				break
			}

			log.Info().
				Str("name", cr.config.Name).
				Str("throughput", fmt.Sprintf("%f/s", metrics.Throughput)).
				Msg("Load test progress")
		}
	}
}

func (cr *ConsoleReporter) getSuccessColor(successRate float64) lipgloss.Color {
	if successRate >= 98 {
		return lipgloss.Color("#04B575")
	} else if successRate >= 95 {
		return lipgloss.Color("#FFB86C")
	}
	return lipgloss.Color("#F25D94")
}

func (cr *ConsoleReporter) printFancyProgress(metrics *Metrics) {
	runningStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FAFAFA")).
		Background(lipgloss.Color("#7D56F4")).
		Padding(0, 1).
		Bold(true)

	labelStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#7D56F4")).
		Bold(true)

	valueStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#04B575")).
		Bold(true)

	elapsed := time.Since(cr.startTime)

	fmt.Print("\033[H\033[2J")
	fmt.Printf("%s\n\n", runningStyle.Render("🚀 Load Test Running "+cr.config.Name))

	fmt.Printf("%s %s | %s %s | %s %s\n",
		labelStyle.Render("Elapsed:"), valueStyle.Render(fmt.Sprintf("%.0fs", elapsed.Seconds())),
		labelStyle.Render("Throughput:"), valueStyle.Render(fmt.Sprintf("%.1f req/s", metrics.Throughput)),
		labelStyle.Render("Requests:"), valueStyle.Render(fmt.Sprintf("%d", metrics.TotalRequests)))

	if metrics.FailedRequests > 0 {
		errorStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#F25D94")).Bold(true)
		fmt.Printf(" | %s %s",
			labelStyle.Render("Failed:"), errorStyle.Render(fmt.Sprintf("%d", metrics.FailedRequests)))
	}

	fmt.Printf("\n\n%s",
		lipgloss.NewStyle().Foreground(lipgloss.Color("#666666")).Italic(true).
			Render("Press Ctrl+C to stop the test..."))
}

func (cr *ConsoleReporter) printFancyResult(metrics *Metrics) {
	titleStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FAFAFA")).
		Background(lipgloss.Color("#04B575")).
		Padding(0, 1).
		Bold(true)

	labelStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#7D56F4")).
		Bold(true)

	valueStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#04B575")).
		Bold(true)

	errorStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#F25D94")).
		Bold(true)

	successRate := float64(0)
	if metrics.TotalRequests > 0 {
		successRate = float64(metrics.SuccessRequests) / float64(metrics.TotalRequests) * 100
	}
	successColor := cr.getSuccessColor(successRate)
	successStyle := lipgloss.NewStyle().Foreground(successColor).Bold(true)

	elapsed := time.Since(cr.startTime)

	fmt.Print("\033[H\033[2J")
	fmt.Printf("%s\n\n", titleStyle.Render("✅ Load Test Complete: "+cr.config.Name))

	fmt.Printf("%s %s | %s %s\n\n",
		labelStyle.Render("Duration:"), valueStyle.Render(fmt.Sprintf("%.0fs", elapsed.Seconds())),
		labelStyle.Render("Throughput:"), valueStyle.Render(fmt.Sprintf("%.1f req/s", metrics.Throughput)))

	fmt.Printf("%s %s\n",
		labelStyle.Render("Total Requests:"), valueStyle.Render(fmt.Sprintf("%d", metrics.TotalRequests)))
	fmt.Printf("%s %s | %s %s\n",
		labelStyle.Render("Success:"), valueStyle.Render(fmt.Sprintf("%d", metrics.SuccessRequests)),
		labelStyle.Render("Failed:"), errorStyle.Render(fmt.Sprintf("%d", metrics.FailedRequests)))
	fmt.Printf("%s %s\n\n",
		labelStyle.Render("Success Rate:"), successStyle.Render(fmt.Sprintf("%.1f%%", successRate)))

	fmt.Printf("%s\n", labelStyle.Render("Latency Metrics:"))
	fmt.Printf("  %s %s | %s %s | %s %s\n",
		labelStyle.Render("Avg:"), valueStyle.Render(fmt.Sprintf("%dms", metrics.AvgLatency.Milliseconds())),
		labelStyle.Render("Min:"), valueStyle.Render(fmt.Sprintf("%dms", metrics.MinLatency.Milliseconds())),
		labelStyle.Render("Max:"), valueStyle.Render(fmt.Sprintf("%dms", metrics.MaxLatency.Milliseconds())))
	fmt.Printf("  %s %s | %s %s\n\n",
		labelStyle.Render("P95:"), valueStyle.Render(fmt.Sprintf("%dms", metrics.P95Latency.Milliseconds())),
		labelStyle.Render("P99:"), valueStyle.Render(fmt.Sprintf("%dms", metrics.P99Latency.Milliseconds())))

	if metrics.FailedRequests > 0 {
		fmt.Printf("%s %s\n",
			labelStyle.Render("Error Rate:"), errorStyle.Render(fmt.Sprintf("%.2f%%", metrics.ErrorRate)))
	}
}

func (cr *ConsoleReporter) Report() error {
	metrics := cr.metricsCollector.GetMetrics()

	if cr.config.Metrics.Reporter == "console" {
		cr.printFancyResult(metrics)
		return nil
	}

	log.Info().
		Str("name", cr.config.Name).
		Int64("total_requests", metrics.TotalRequests).
		Int64("success_requests", metrics.SuccessRequests).
		Int64("failed_requests", metrics.FailedRequests).
		Int64("min_request_time", metrics.MinLatency.Milliseconds()).
		Int64("max_request_time", metrics.MaxLatency.Milliseconds()).
		Int64("p95_latency", metrics.P95Latency.Milliseconds()).
		Int64("p99_latency", metrics.P99Latency.Milliseconds()).
		Int64("avg_latency", metrics.AvgLatency.Milliseconds()).
		Float64("throughput", metrics.Throughput).
		Msgf("Load test results")

	return nil
}
