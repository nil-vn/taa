package audit

import "recruitment-automation/internal/platform/auth"

// Event describes a security-relevant action to append to the audit log.
//
// Tenant and actor identifiers are always derived from Actor. Changes may
// contain only JSON-compatible values and are redacted before persistence.
type Event struct {
	Actor        auth.ActorContext
	Action       string
	ResourceType string
	ResourceID   string
	RequestID    string
	Changes      map[string]any
}
