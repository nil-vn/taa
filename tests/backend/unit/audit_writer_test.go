package unit_test

import (
	"testing"
	"time"

	"recruitment-automation/internal/audit"
	"recruitment-automation/tests/helpers/fakeclock"
	"recruitment-automation/tests/helpers/fakeid"
)

// FR13-UNIT-001
func TestAuditWriterRequiresInjectedIDAndClock(t *testing.T) {
	ids := fakeid.New("00000000-0000-4000-8000-000000000706")
	auditClock := fakeclock.New(time.Date(2026, time.July, 24, 0, 0, 0, 0, time.UTC))

	if _, err := audit.NewWriter(nil, auditClock); err == nil {
		t.Fatal("nil audit ID generator must be rejected")
	}
	if _, err := audit.NewWriter(ids, nil); err == nil {
		t.Fatal("nil audit clock must be rejected")
	}
	if _, err := audit.NewWriter(ids, auditClock); err != nil {
		t.Fatalf("valid audit writer dependencies rejected: %v", err)
	}
}
