package audit

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"recruitment-automation/internal/platform/auth"
	"recruitment-automation/internal/platform/clock"
	"recruitment-automation/internal/platform/database"
	"recruitment-automation/internal/platform/database/sqlcgen"
	"recruitment-automation/internal/platform/idgen"
)

const maximumAuditFieldLength = 128

// Writer appends audit events through the transaction supplied by a business service.
type Writer struct {
	ids   idgen.IDGenerator
	clock clock.Clock
}

// NewWriter creates an audit writer with injectable ID and time sources.
func NewWriter(ids idgen.IDGenerator, auditClock clock.Clock) (*Writer, error) {
	if ids == nil {
		return nil, errors.New("audit ID generator is required")
	}
	if auditClock == nil {
		return nil, errors.New("audit clock is required")
	}
	return &Writer{ids: ids, clock: auditClock}, nil
}

// Append records one event using dbtx. Business services must pass the DBTX
// received from database.TransactionRunner so the mutation and audit insert
// commit or roll back atomically.
func (writer *Writer) Append(ctx context.Context, dbtx database.DBTX, event Event) error {
	if dbtx == nil {
		return errors.New("audit transaction is required")
	}
	if err := validateEvent(event); err != nil {
		return err
	}

	changes, err := redactChanges(event.Changes)
	if err != nil {
		return err
	}
	eventID, err := writer.ids.NewID()
	if err != nil {
		return fmt.Errorf("generate audit event ID: %w", err)
	}
	if err := validateField("generated ID", eventID); err != nil {
		return err
	}

	createdAt := writer.clock.Now().UTC().Format(time.RFC3339Nano)
	err = sqlcgen.New(dbtx).InsertAuditEvent(ctx, sqlcgen.InsertAuditEventParams{
		ID:           eventID,
		TenantID:     event.Actor.TenantID(),
		ActorType:    string(event.Actor.Type()),
		ActorID:      auditActorID(event.Actor),
		Action:       event.Action,
		ResourceType: event.ResourceType,
		ResourceID:   event.ResourceID,
		RequestID:    event.RequestID,
		ChangesJson:  string(changes),
		CreatedAt:    createdAt,
	})
	if err != nil {
		return fmt.Errorf("append audit event: %w", err)
	}
	return nil
}

func auditActorID(actor auth.ActorContext) sql.NullString {
	if actor.Type() == auth.ActorTypeAnonymous {
		return sql.NullString{}
	}
	return sql.NullString{String: actor.ActorID(), Valid: true}
}

func validateEvent(event Event) error {
	if !event.Actor.Valid() {
		return errors.New("audit actor context is required")
	}
	for field, value := range map[string]string{
		"action":        event.Action,
		"resource type": event.ResourceType,
		"resource ID":   event.ResourceID,
		"request ID":    event.RequestID,
	} {
		if err := validateField(field, value); err != nil {
			return err
		}
	}
	return nil
}

func validateField(field string, value string) error {
	if value == "" || strings.TrimSpace(value) != value {
		return fmt.Errorf("audit %s is required", field)
	}
	if len(value) > maximumAuditFieldLength {
		return fmt.Errorf("audit %s exceeds %d bytes", field, maximumAuditFieldLength)
	}
	return nil
}
