-- name: InsertAuditEvent :exec
INSERT INTO audit_events (
    id,
    tenant_id,
    actor_type,
    actor_id,
    action,
    resource_type,
    resource_id,
    request_id,
    changes_json,
    created_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?);
