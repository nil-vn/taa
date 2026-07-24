package integration_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"recruitment-automation/db/migrations"
	"recruitment-automation/internal/audit"
	"recruitment-automation/internal/platform/auth"
	platformdatabase "recruitment-automation/internal/platform/database"
	"recruitment-automation/tests/helpers/fakeclock"
	"recruitment-automation/tests/helpers/fakeid"
)

// FR13-INT-001
func TestAuditWriterAppendsCanonicalTenantActorResourceAndAllowlistedChanges(t *testing.T) {
	runtime := openMigratedAuditRuntime(t)
	now := time.Date(2026, time.July, 24, 8, 15, 30, 123_000_000, time.FixedZone("test", 9*60*60))
	writer := newAuditWriter(
		t,
		fakeid.New("00000000-0000-4000-8000-000000000701"),
		fakeclock.New(now),
	)
	actor := newAuditStaffActor(t)
	changesDocument := map[string]any{
		"current_stage_key": map[string]any{
			"before": "screening",
			"after":  "interview",
		},
		"changed_fields": []string{
			"candidate_email",
			"magic_token",
			"assessment_answers",
		},
	}
	safeChanges, err := audit.ParseChanges(changesDocument)
	if err != nil {
		t.Fatalf("create safe audit changes: %v", err)
	}
	changesDocument["payload"] = "synthetic-token-added-after-validation"
	changesDocument["current_stage_key"].(map[string]any)["after"] = "candidate@example.invalid"

	err = runtime.InTransaction(context.Background(), func(dbtx platformdatabase.DBTX) error {
		return writer.Append(context.Background(), dbtx, audit.Event{
			Actor:        actor,
			Action:       "application.stage_changed",
			ResourceType: "application",
			ResourceID:   "application-001",
			RequestID:    "audit-request-001",
			Changes:      safeChanges,
		})
	})
	if err != nil {
		t.Fatalf("append audit event: %v", err)
	}

	var (
		id           string
		tenantID     string
		actorType    string
		actorID      string
		action       string
		resourceType string
		resourceID   string
		requestID    string
		changesJSON  string
		createdAt    string
	)
	err = runtime.SQLDB().QueryRowContext(
		context.Background(),
		`SELECT id, tenant_id, actor_type, actor_id, action, resource_type,
		        resource_id, request_id, changes_json, created_at
		   FROM audit_events`,
	).Scan(
		&id,
		&tenantID,
		&actorType,
		&actorID,
		&action,
		&resourceType,
		&resourceID,
		&requestID,
		&changesJSON,
		&createdAt,
	)
	if err != nil {
		t.Fatalf("query audit event: %v", err)
	}
	if id != "00000000-0000-4000-8000-000000000701" ||
		tenantID != "tenant-001" ||
		actorType != string(auth.ActorTypeStaff) ||
		actorID != "user-001" ||
		action != "application.stage_changed" ||
		resourceType != "application" ||
		resourceID != "application-001" ||
		requestID != "audit-request-001" ||
		createdAt != "2026-07-23T23:15:30.123Z" {
		t.Fatalf(
			"unexpected audit event: id=%q tenant=%q actor=%q/%q action=%q resource=%q/%q request=%q created=%q",
			id,
			tenantID,
			actorType,
			actorID,
			action,
			resourceType,
			resourceID,
			requestID,
			createdAt,
		)
	}

	for _, sensitive := range []string{
		"candidate@example.invalid",
		"synthetic-token",
		"sensitive answer",
		"synthetic-token-added-after-validation",
	} {
		if strings.Contains(changesJSON, sensitive) {
			t.Fatalf("audit changes leaked %q: %s", sensitive, changesJSON)
		}
	}
	var changes map[string]any
	if err := json.Unmarshal([]byte(changesJSON), &changes); err != nil {
		t.Fatalf("decode audit changes: %v", err)
	}
	stage, ok := changes["current_stage_key"].(map[string]any)
	if !ok || stage["before"] != "screening" || stage["after"] != "interview" {
		t.Fatalf("safe stage change was not preserved: %#v", changes["current_stage_key"])
	}
	changedFields, ok := changes["changed_fields"].([]any)
	if !ok || len(changedFields) != 3 {
		t.Fatalf("changed_fields = %#v, want three value-free markers", changes["changed_fields"])
	}
	for _, want := range []string{"candidate_email", "magic_token", "assessment_answers"} {
		found := false
		for _, field := range changedFields {
			if field == want {
				found = true
			}
		}
		if !found {
			t.Fatalf("changed_fields = %#v, missing %q", changedFields, want)
		}
	}
}

// FR13-INT-002
func TestAuditWriterParticipatesInBusinessTransactionCommitAndRollback(t *testing.T) {
	runtime := openMigratedAuditRuntime(t)
	if _, err := runtime.SQLDB().ExecContext(
		context.Background(),
		`CREATE TABLE business_mutations (id TEXT PRIMARY KEY NOT NULL)`,
	); err != nil {
		t.Fatalf("create business table: %v", err)
	}
	writer := newAuditWriter(
		t,
		fakeid.New(
			"00000000-0000-4000-8000-000000000702",
			"00000000-0000-4000-8000-000000000703",
		),
		fakeclock.New(time.Date(2026, time.July, 24, 0, 0, 0, 0, time.UTC)),
	)
	actor := newAuditStaffActor(t)
	appendMutation := func(dbtx platformdatabase.DBTX, businessID string) error {
		if _, err := dbtx.ExecContext(
			context.Background(),
			`INSERT INTO business_mutations (id) VALUES (?)`,
			businessID,
		); err != nil {
			return err
		}
		return writer.Append(context.Background(), dbtx, audit.Event{
			Actor:        actor,
			Action:       "business.changed",
			ResourceType: "business",
			ResourceID:   businessID,
			RequestID:    "audit-transaction-request",
		})
	}

	rollbackMarker := errors.New("synthetic business failure")
	err := runtime.InTransaction(context.Background(), func(dbtx platformdatabase.DBTX) error {
		if err := appendMutation(dbtx, "business-rollback"); err != nil {
			return err
		}
		return rollbackMarker
	})
	if !errors.Is(err, rollbackMarker) {
		t.Fatalf("rollback transaction error = %v", err)
	}
	assertTableCount(t, runtime, "business_mutations", 0)
	assertTableCount(t, runtime, "audit_events", 0)

	err = runtime.InTransaction(context.Background(), func(dbtx platformdatabase.DBTX) error {
		return appendMutation(dbtx, "business-commit")
	})
	if err != nil {
		t.Fatalf("commit business and audit event: %v", err)
	}
	assertTableCount(t, runtime, "business_mutations", 1)
	assertTableCount(t, runtime, "audit_events", 1)
}

// SEC-AUDIT-001
func TestSEC_AUDIT_001_AuditEventsRejectUpdateAndDeleteEvenThroughDirectDatabaseAccess(t *testing.T) {
	runtime := openMigratedAuditRuntime(t)
	writer := newAuditWriter(
		t,
		fakeid.New("00000000-0000-4000-8000-000000000704"),
		fakeclock.New(time.Date(2026, time.July, 24, 0, 0, 0, 0, time.UTC)),
	)
	err := runtime.InTransaction(context.Background(), func(dbtx platformdatabase.DBTX) error {
		return writer.Append(context.Background(), dbtx, audit.Event{
			Actor:        newAuditStaffActor(t),
			Action:       "application.changed",
			ResourceType: "application",
			ResourceID:   "application-001",
			RequestID:    "audit-immutability-request",
		})
	})
	if err != nil {
		t.Fatalf("append audit event: %v", err)
	}

	for name, statement := range map[string]string{
		"update": `UPDATE audit_events SET action = 'tampered'`,
		"delete": `DELETE FROM audit_events`,
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := runtime.SQLDB().ExecContext(context.Background(), statement); err == nil {
				t.Fatalf("%s audit event unexpectedly succeeded", name)
			} else if !strings.Contains(err.Error(), "audit_events are append-only") {
				t.Fatalf("%s error = %v, want append-only rejection", name, err)
			}
		})
	}

	assertTableCount(t, runtime, "audit_events", 1)
	var action string
	if err := runtime.SQLDB().QueryRowContext(
		context.Background(),
		`SELECT action FROM audit_events`,
	).Scan(&action); err != nil {
		t.Fatalf("query immutable action: %v", err)
	}
	if action != "application.changed" {
		t.Fatalf("audit action = %q after rejected mutations", action)
	}
}

// FR13-INT-003
func TestAuditWriterRejectsInvalidEventsBeforeInsert(t *testing.T) {
	runtime := openMigratedAuditRuntime(t)
	writer := newAuditWriter(
		t,
		fakeid.New("00000000-0000-4000-8000-000000000705"),
		fakeclock.New(time.Date(2026, time.July, 24, 0, 0, 0, 0, time.UTC)),
	)

	err := runtime.InTransaction(context.Background(), func(dbtx platformdatabase.DBTX) error {
		return writer.Append(context.Background(), dbtx, audit.Event{
			Actor:        auth.ActorContext{},
			Action:       "application.changed",
			ResourceType: "application",
			ResourceID:   "application-001",
			RequestID:    "audit-invalid-request",
		})
	})
	if err == nil || !strings.Contains(err.Error(), "actor context") {
		t.Fatalf("invalid actor error = %v", err)
	}
	assertTableCount(t, runtime, "audit_events", 0)
}

// SEC-AUDIT-002
func TestSEC_AUDIT_002_AnonymousAuditUsesNullIdentityAndSchemaRejectsInvalidPairings(t *testing.T) {
	runtime := openMigratedAuditRuntime(t)
	writer := newAuditWriter(
		t,
		fakeid.New("00000000-0000-4000-8000-000000000707"),
		fakeclock.New(time.Date(2026, time.July, 24, 0, 0, 0, 0, time.UTC)),
	)
	scope, err := auth.NewPublicScope(auth.PublicActionCreateApplication, "job-001")
	if err != nil {
		t.Fatalf("create public scope: %v", err)
	}
	actor, err := auth.NewAnonymousContext("tenant-001", scope)
	if err != nil {
		t.Fatalf("create anonymous actor: %v", err)
	}

	err = runtime.InTransaction(context.Background(), func(dbtx platformdatabase.DBTX) error {
		return writer.Append(context.Background(), dbtx, audit.Event{
			Actor:        actor,
			Action:       "public_application.created",
			ResourceType: "job",
			ResourceID:   "job-001",
			RequestID:    "audit-anonymous-request",
		})
	})
	if err != nil {
		t.Fatalf("append anonymous audit event: %v", err)
	}

	var (
		actorType string
		actorID   sql.NullString
	)
	if err := runtime.SQLDB().QueryRowContext(
		context.Background(),
		`SELECT actor_type, actor_id FROM audit_events`,
	).Scan(&actorType, &actorID); err != nil {
		t.Fatalf("query anonymous audit actor: %v", err)
	}
	if actorType != string(auth.ActorTypeAnonymous) || actorID.Valid {
		t.Fatalf("anonymous audit actor = %q/%+v, want anonymous/NULL", actorType, actorID)
	}

	for name, values := range map[string][]any{
		"anonymous with identity": {
			"00000000-0000-4000-8000-000000000708", "anonymous", "spoofed-id",
		},
		"identified actor without identity": {
			"00000000-0000-4000-8000-000000000709", "system", nil,
		},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := runtime.SQLDB().ExecContext(
				context.Background(),
				`INSERT INTO audit_events (
					id, tenant_id, actor_type, actor_id, action, resource_type,
					resource_id, request_id, changes_json, created_at
				) VALUES (?, 'tenant-001', ?, ?, 'invalid', 'job', 'job-001',
					'invalid-request', '{}', '2026-07-24T00:00:00Z')`,
				values...,
			)
			if err == nil {
				t.Fatal("invalid audit actor pairing unexpectedly inserted")
			}
		})
	}
}

func openMigratedAuditRuntime(t *testing.T) *platformdatabase.Runtime {
	t.Helper()
	runtime := openDatabaseRuntime(t, "audit.db", platformdatabase.DefaultBusyTimeout)
	migrator, err := platformdatabase.NewMigrator(runtime.SQLDB(), migrations.Files)
	if err != nil {
		t.Fatalf("create migrator: %v", err)
	}
	if _, err := migrator.Up(context.Background()); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	return runtime
}

func newAuditWriter(
	t *testing.T,
	ids *fakeid.Generator,
	auditClock *fakeclock.Clock,
) *audit.Writer {
	t.Helper()
	writer, err := audit.NewWriter(ids, auditClock)
	if err != nil {
		t.Fatalf("create audit writer: %v", err)
	}
	return writer
}

func newAuditStaffActor(t *testing.T) auth.ActorContext {
	t.Helper()
	actor, err := auth.NewStaffContext("user-001", "tenant-001", auth.RoleRecruiter, nil)
	if err != nil {
		t.Fatalf("create audit actor: %v", err)
	}
	return actor
}

func assertTableCount(
	t *testing.T,
	runtime *platformdatabase.Runtime,
	table string,
	want int,
) {
	t.Helper()
	var got int
	query := `SELECT COUNT(*) FROM ` + table // #nosec G202 -- test-only fixed table names.
	if err := runtime.SQLDB().QueryRowContext(context.Background(), query).Scan(&got); err != nil {
		t.Fatalf("query %s count: %v", table, err)
	}
	if got != want {
		t.Fatalf("%s count = %d, want %d", table, got, want)
	}
}
