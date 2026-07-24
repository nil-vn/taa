package unit_test

import (
	"bytes"
	"encoding/json"
	"math"
	"strings"
	"sync"
	"testing"
	"time"

	"recruitment-automation/internal/platform/logging"
	"recruitment-automation/internal/platform/observability"
)

// NFR-OBSERVABILITY-001
func TestStructuredLoggerEmitsJSONAtConfiguredLevelWithServiceContext(t *testing.T) {
	var output bytes.Buffer
	logger, err := logging.NewJSON(&output, "warn", "api")
	if err != nil {
		t.Fatalf("create structured logger: %v", err)
	}

	logger.Info("filtered message", "request_id", "filtered-request")
	logger.Warn(
		"request degraded",
		"request_id", "request-001",
		"status", 503,
		"magic_token", "synthetic-sensitive-token",
	)

	lines := bytes.Split(bytes.TrimSpace(output.Bytes()), []byte("\n"))
	if len(lines) != 1 {
		t.Fatalf("structured log lines = %d, want 1: %s", len(lines), output.String())
	}
	var entry map[string]any
	if err := json.Unmarshal(lines[0], &entry); err != nil {
		t.Fatalf("decode structured log: %v", err)
	}
	if entry["level"] != "WARN" ||
		entry["msg"] != "request degraded" ||
		entry["service"] != "api" ||
		entry["request_id"] != "request-001" ||
		entry["status"] != float64(503) ||
		entry["magic_token"] != "[REDACTED]" {
		t.Fatalf("unexpected structured log: %#v", entry)
	}
	if bytes.Contains(output.Bytes(), []byte("filtered-request")) ||
		bytes.Contains(output.Bytes(), []byte("synthetic-sensitive-token")) {
		t.Fatalf("structured log filtering/redaction failed: %s", output.String())
	}
	logTime, _ := entry["time"].(string)
	if !strings.HasSuffix(logTime, "Z") {
		t.Fatalf("structured log time = %q, want UTC", logTime)
	}

	if _, err := logging.NewJSON(&output, "verbose", "api"); err == nil {
		t.Fatal("invalid log level must be rejected")
	}
	if _, err := logging.NewJSON(&output, "info", ""); err == nil {
		t.Fatal("empty service name must be rejected")
	}
}

// NFR-OBSERVABILITY-002
func TestMetricsRegistryRecordsConcurrentCountersGaugesAndDurations(t *testing.T) {
	registry := observability.NewRegistry(true)
	var group sync.WaitGroup
	for range 100 {
		group.Add(1)
		go func() {
			defer group.Done()
			if err := registry.IncrementCounter("jobs_processed_total"); err != nil {
				t.Errorf("increment counter: %v", err)
			}
			if err := registry.ObserveDuration("job_duration_seconds", 10*time.Millisecond); err != nil {
				t.Errorf("observe duration: %v", err)
			}
		}()
	}
	group.Wait()
	if err := registry.SetGauge("queue_depth", 7); err != nil {
		t.Fatalf("set gauge: %v", err)
	}

	snapshot := registry.Snapshot()
	if snapshot.Counters["jobs_processed_total"] != 100 {
		t.Fatalf("jobs counter = %d, want 100", snapshot.Counters["jobs_processed_total"])
	}
	if snapshot.Gauges["queue_depth"] != 7 {
		t.Fatalf("queue gauge = %v, want 7", snapshot.Gauges["queue_depth"])
	}
	duration := snapshot.Durations["job_duration_seconds"]
	if duration.Count != 100 ||
		duration.Total != time.Second ||
		duration.Max != 10*time.Millisecond {
		t.Fatalf("duration snapshot = %+v", duration)
	}

	snapshot.Counters["jobs_processed_total"] = 0
	if registry.Snapshot().Counters["jobs_processed_total"] != 100 {
		t.Fatal("metrics snapshot must be detached from registry state")
	}
	if err := registry.IncrementCounter("Invalid-Name"); err == nil {
		t.Fatal("invalid metric name must be rejected")
	}
	if err := registry.SetGauge("queue_depth", math.NaN()); err == nil {
		t.Fatal("non-finite gauge must be rejected")
	}
	if err := registry.ObserveDuration("job_duration_seconds", -time.Second); err == nil {
		t.Fatal("negative duration must be rejected")
	}
}

// NFR-OBSERVABILITY-003
func TestDisabledMetricsRegistryIsANoOp(t *testing.T) {
	registry := observability.NewRegistry(false)
	if err := registry.IncrementCounter("requests_total"); err != nil {
		t.Fatalf("disabled counter observation: %v", err)
	}
	if err := registry.SetGauge("queue_depth", 3); err != nil {
		t.Fatalf("disabled gauge observation: %v", err)
	}
	if err := registry.ObserveDuration("request_duration_seconds", time.Second); err != nil {
		t.Fatalf("disabled duration observation: %v", err)
	}
	snapshot := registry.Snapshot()
	if len(snapshot.Counters) != 0 || len(snapshot.Gauges) != 0 || len(snapshot.Durations) != 0 {
		t.Fatalf("disabled registry retained metrics: %+v", snapshot)
	}
}
