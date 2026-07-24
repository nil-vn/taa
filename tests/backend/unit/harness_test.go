package unit_test

import (
	"testing"
	"time"

	"recruitment-automation/tests/helpers/fakeclock"
)

// NFR-TEST-001
func TestGivenFakeClockWhenAdvancedThenTimeIsDeterministic(t *testing.T) {
	start := time.Date(2026, time.July, 23, 0, 0, 0, 0, time.UTC)
	clock := fakeclock.New(start)
	clock.Advance(15 * time.Minute)

	want := start.Add(15 * time.Minute)
	if got := clock.Now(); !got.Equal(want) {
		t.Fatalf("Now() = %s, want %s", got, want)
	}
}
