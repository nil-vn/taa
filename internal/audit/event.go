package audit

import "recruitment-automation/internal/platform/auth"

// Event describes a security-relevant action to append to the audit log.
//
// Tenant and actor identifiers are always derived from Actor. Changes is an
// opaque, validated allowlist that cannot carry arbitrary caller metadata.
type Event struct {
	Actor        auth.ActorContext
	Action       string
	ResourceType string
	ResourceID   string
	RequestID    string
	Changes      Changes
}
