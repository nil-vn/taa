package observability

import (
	"errors"
	"math"
	"regexp"
	"sync"
	"time"
)

const (
	MetricHTTPRequestsTotal   = "http_requests_total"
	MetricHTTPErrorsTotal     = "http_errors_total"
	MetricHTTPRequestDuration = "http_request_duration_seconds"
)

var metricNamePattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

type DurationSnapshot struct {
	Count uint64
	Total time.Duration
	Max   time.Duration
}

type Snapshot struct {
	Counters  map[string]uint64
	Gauges    map[string]float64
	Durations map[string]DurationSnapshot
}

type Registry struct {
	enabled bool

	mu        sync.RWMutex
	counters  map[string]uint64
	gauges    map[string]float64
	durations map[string]DurationSnapshot
}

// NewRegistry creates a process-local metrics registry. A disabled registry
// accepts observations as no-ops so callers do not need configuration branches.
func NewRegistry(enabled bool) *Registry {
	return &Registry{
		enabled:   enabled,
		counters:  make(map[string]uint64),
		gauges:    make(map[string]float64),
		durations: make(map[string]DurationSnapshot),
	}
}

func (registry *Registry) Enabled() bool {
	return registry != nil && registry.enabled
}

func (registry *Registry) IncrementCounter(name string) error {
	if err := validateMetricName(name); err != nil {
		return err
	}
	if !registry.Enabled() {
		return nil
	}
	registry.mu.Lock()
	defer registry.mu.Unlock()
	registry.counters[name]++
	return nil
}

func (registry *Registry) SetGauge(name string, value float64) error {
	if err := validateMetricName(name); err != nil {
		return err
	}
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return errors.New("metric gauge value must be finite")
	}
	if !registry.Enabled() {
		return nil
	}
	registry.mu.Lock()
	defer registry.mu.Unlock()
	registry.gauges[name] = value
	return nil
}

func (registry *Registry) ObserveDuration(name string, duration time.Duration) error {
	if err := validateMetricName(name); err != nil {
		return err
	}
	if duration < 0 {
		return errors.New("metric duration must not be negative")
	}
	if !registry.Enabled() {
		return nil
	}
	registry.mu.Lock()
	defer registry.mu.Unlock()
	snapshot := registry.durations[name]
	snapshot.Count++
	snapshot.Total += duration
	if duration > snapshot.Max {
		snapshot.Max = duration
	}
	registry.durations[name] = snapshot
	return nil
}

// Snapshot returns a detached view safe for metrics exporters and tests.
func (registry *Registry) Snapshot() Snapshot {
	snapshot := Snapshot{
		Counters:  make(map[string]uint64),
		Gauges:    make(map[string]float64),
		Durations: make(map[string]DurationSnapshot),
	}
	if registry == nil {
		return snapshot
	}

	registry.mu.RLock()
	defer registry.mu.RUnlock()
	for name, value := range registry.counters {
		snapshot.Counters[name] = value
	}
	for name, value := range registry.gauges {
		snapshot.Gauges[name] = value
	}
	for name, value := range registry.durations {
		snapshot.Durations[name] = value
	}
	return snapshot
}

func validateMetricName(name string) error {
	if !metricNamePattern.MatchString(name) {
		return errors.New("metric name must use lowercase snake_case")
	}
	return nil
}
