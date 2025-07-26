package core

import (
	"sort"
	"sync"
	"time"

	"github.com/rs/zerolog/log"
)

type Metrics struct {
	TotalRequests   int64 `json:"total_requests"`
	SuccessRequests int64 `json:"success_requests"`
	FailedRequests  int64 `json:"failed_requests"`

	AvgLatency time.Duration `json:"avg_latency"`
	P95Latency time.Duration `json:"p95_latency"`
	P99Latency time.Duration `json:"p99_latency"`
	MinLatency time.Duration `json:"min_latency"`
	MaxLatency time.Duration `json:"max_latency"`

	Throughput   float64       `json:"throughput"`
	ErrorRate    float64       `json:"error_rate"`
	TestDuration time.Duration `json:"test_duration"`
}

type MetricsCollector struct {
	mu sync.RWMutex

	startTime      time.Time
	lastResultTime time.Time

	totalRequests   int64
	successRequests int64
	failedRequests  int64

	latencies []time.Duration
	errors    map[string]int64
}

func NewMetricsCollector() *MetricsCollector {
	log.Debug().Msg("Creating new metricsCollector collector")
	return &MetricsCollector{
		startTime: time.Now(),
		errors:    make(map[string]int64),
		latencies: make([]time.Duration, 0, 1000),
	}
}

func (mc *MetricsCollector) Record(result *Result) {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	mc.totalRequests++
	mc.lastResultTime = time.Now()

	if result.Success {
		mc.successRequests++
		mc.latencies = append(mc.latencies, result.Duration)
	} else {
		mc.failedRequests++

		errorKey := "unknown"
		if result.Error != nil {
			errorKey = result.Error.Error()
		}
		mc.errors[errorKey]++
	}
}

func (mc *MetricsCollector) GetMetrics() *Metrics {
	mc.mu.RLock()
	defer mc.mu.RUnlock()

	metrics := &Metrics{
		TotalRequests:   mc.totalRequests,
		SuccessRequests: mc.successRequests,
		FailedRequests:  mc.failedRequests,
	}

	testDuration := mc.lastResultTime.Sub(mc.startTime)
	if testDuration == 0 {
		testDuration = time.Since(mc.startTime)
	}

	if testDuration > 0 {
		metrics.Throughput = float64(mc.totalRequests) / testDuration.Seconds()
	}

	if mc.totalRequests > 0 {
		metrics.ErrorRate = float64(mc.failedRequests / mc.totalRequests * 100)
	}

	if len(mc.latencies) > 0 {
		sortedLatencies := make([]time.Duration, len(mc.latencies))
		copy(sortedLatencies, mc.latencies)
		sort.Slice(sortedLatencies, func(i, j int) bool { return sortedLatencies[i] < sortedLatencies[j] })

		metrics.MinLatency = sortedLatencies[0]
		metrics.MaxLatency = sortedLatencies[len(sortedLatencies)-1]

		var totalLatency time.Duration
		for _, latency := range sortedLatencies {
			totalLatency += latency
		}

		metrics.AvgLatency = totalLatency / time.Duration(mc.totalRequests)
		metrics.P95Latency = percentile(sortedLatencies, 0.95)
		metrics.P99Latency = percentile(sortedLatencies, 0.99)
	}

	return metrics
}

func percentile(sortedLatencies []time.Duration, percentile float32) time.Duration {
	if len(sortedLatencies) == 0 {
		return 0
	}

	index := int(float32(len(sortedLatencies)) * percentile)
	if index >= len(sortedLatencies) {
		index = len(sortedLatencies) - 1
	}

	return sortedLatencies[index]
}

func (mc *MetricsCollector) GetErrorBreakdown() map[string]int64 {
	mc.mu.RLock()
	defer mc.mu.RUnlock()

	errorCopy := make(map[string]int64)
	for k, v := range mc.errors {
		errorCopy[k] = v
	}

	return errorCopy
}
