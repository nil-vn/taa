-- +goose Up
DROP TRIGGER audit_events_prevent_update;
DROP TRIGGER audit_events_prevent_delete;
DROP INDEX audit_events_tenant_created_at_id_idx;

ALTER TABLE audit_events RENAME TO audit_events_before_anonymous_actor;

CREATE TABLE audit_events (
    id TEXT PRIMARY KEY NOT NULL CHECK (length(id) BETWEEN 1 AND 128),
    tenant_id TEXT NOT NULL CHECK (length(tenant_id) BETWEEN 1 AND 128),
    actor_type TEXT NOT NULL CHECK (actor_type IN ('staff', 'candidate', 'system', 'anonymous')),
    actor_id TEXT CHECK (actor_id IS NULL OR length(actor_id) BETWEEN 1 AND 128),
    action TEXT NOT NULL CHECK (length(action) BETWEEN 1 AND 128),
    resource_type TEXT NOT NULL CHECK (length(resource_type) BETWEEN 1 AND 128),
    resource_id TEXT NOT NULL CHECK (length(resource_id) BETWEEN 1 AND 128),
    request_id TEXT NOT NULL CHECK (length(request_id) BETWEEN 1 AND 128),
    changes_json TEXT NOT NULL DEFAULT '{}',
    created_at TEXT NOT NULL,
    CHECK (
        (actor_type = 'anonymous' AND actor_id IS NULL)
        OR
        (actor_type IN ('staff', 'candidate', 'system') AND actor_id IS NOT NULL)
    )
);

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
)
SELECT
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
FROM audit_events_before_anonymous_actor;

DROP TABLE audit_events_before_anonymous_actor;

CREATE INDEX audit_events_tenant_created_at_id_idx
    ON audit_events (tenant_id, created_at DESC, id DESC);

-- +goose StatementBegin
CREATE TRIGGER audit_events_prevent_update
BEFORE UPDATE ON audit_events
BEGIN
    SELECT RAISE(ABORT, 'audit_events are append-only');
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER audit_events_prevent_delete
BEFORE DELETE ON audit_events
BEGIN
    SELECT RAISE(ABORT, 'audit_events are append-only');
END;
-- +goose StatementEnd
