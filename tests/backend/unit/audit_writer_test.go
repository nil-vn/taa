package unit_test

import (
	"strings"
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

// FR13-UNIT-002
func TestAuditChangesAcceptOnlyCanonicalValueFreeMarkersAndStateTransitions(t *testing.T) {
	_, err := audit.ParseChanges(map[string]any{
		"current_stage_key": map[string]any{
			"before": "screening",
			"after":  "interview",
		},
		"changed_fields": []string{
			"candidate_email",
			"assessment_answers",
			"ai_context",
			"search_query",
			"file_binary",
		},
	})
	if err != nil {
		t.Fatalf("canonical audit changes rejected: %v", err)
	}

	if _, err := audit.ParseChanges(nil); err != nil {
		t.Fatalf("empty audit changes rejected: %v", err)
	}
}

// SEC-AUDIT-003
func TestSEC_AUDIT_003_AuditChangesRejectRawSensitiveValuesAndBypassShapes(t *testing.T) {
	scenarios := []struct {
		name      string
		document  map[string]any
		sensitive string
	}{
		{
			name:      "email under generic before",
			document:  map[string]any{"before": "candidate@example.invalid"},
			sensitive: "candidate@example.invalid",
		},
		{
			name:      "token under generic value",
			document:  map[string]any{"value": "synthetic-token-must-not-persist"},
			sensitive: "synthetic-token-must-not-persist",
		},
		{
			name:      "CV under payload",
			document:  map[string]any{"payload": "synthetic CV private history"},
			sensitive: "synthetic CV private history",
		},
		{
			name: "answer in nested list and map",
			document: map[string]any{
				"payload": []any{
					map[string]any{"after": "synthetic assessment answer"},
				},
			},
			sensitive: "synthetic assessment answer",
		},
		{
			name:      "AI context camel case variant",
			document:  map[string]any{"rawAIContext": "synthetic AI context"},
			sensitive: "synthetic AI context",
		},
		{
			name:      "search query camel case variant",
			document:  map[string]any{"rawSearchQuery": "private candidate search"},
			sensitive: "private candidate search",
		},
		{
			name:      "file binary under generic payload",
			document:  map[string]any{"payload": []byte("synthetic-file-binary")},
			sensitive: "synthetic-file-binary",
		},
		{
			name: "raw value under allowlisted state shape",
			document: map[string]any{
				"current_stage_key": map[string]any{
					"before": "screening",
					"after":  "candidate@example.invalid",
				},
			},
			sensitive: "candidate@example.invalid",
		},
		{
			name: "nested object in allowlisted state shape",
			document: map[string]any{
				"current_stage_key": map[string]any{
					"before": "screening",
					"after":  map[string]any{"value": "interview"},
				},
			},
			sensitive: "interview",
		},
		{
			name: "nested object in changed fields",
			document: map[string]any{
				"changed_fields": []any{
					map[string]any{"candidate_email": "candidate@example.invalid"},
				},
			},
			sensitive: "candidate@example.invalid",
		},
		{
			name:      "sensitive naming variant in changed fields",
			document:  map[string]any{"changed_fields": []string{"candidateEmail"}},
			sensitive: "candidateEmail",
		},
		{
			name:      "oversized generic value",
			document:  map[string]any{"payload": strings.Repeat("x", 5*1024)},
			sensitive: strings.Repeat("x", 64),
		},
	}

	for _, scenario := range scenarios {
		t.Run(scenario.name, func(t *testing.T) {
			_, err := audit.ParseChanges(scenario.document)
			if err == nil {
				t.Fatal("unsafe audit changes unexpectedly accepted")
			}
			if strings.Contains(err.Error(), scenario.sensitive) {
				t.Fatalf("validation error leaked raw audit metadata: %v", err)
			}
		})
	}

	if _, err := audit.ParseChanges(map[string]any{
		"changed_fields": []string{"candidate_email", "candidate_email"},
	}); err == nil {
		t.Fatal("duplicate audit marker unexpectedly accepted")
	}
	if _, err := audit.ParseChanges(map[string]any{
		"payload": func() {},
	}); err == nil {
		t.Fatal("non-JSON audit metadata unexpectedly accepted")
	}
}
