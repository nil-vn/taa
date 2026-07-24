-- +goose Up
CREATE TABLE audit_events (
    id TEXT PRIMARY KEY NOT NULL CHECK (length(id) BETWEEN 1 AND 128),
    tenant_id TEXT NOT NULL CHECK (length(tenant_id) BETWEEN 1 AND 128),
    actor_type TEXT NOT NULL CHECK (actor_type IN ('staff', 'candidate', 'system')),
    actor_id TEXT NOT NULL CHECK (length(actor_id) BETWEEN 1 AND 128),
    action TEXT NOT NULL CHECK (length(action) BETWEEN 1 AND 128),
    resource_type TEXT NOT NULL CHECK (length(resource_type) BETWEEN 1 AND 128),
    resource_id TEXT NOT NULL CHECK (length(resource_id) BETWEEN 1 AND 128),
    request_id TEXT NOT NULL CHECK (length(request_id) BETWEEN 1 AND 128),
    changes_json TEXT NOT NULL DEFAULT '{}',
    created_at TEXT NOT NULL
);

CREATE INDEX audit_events_tenant_created_at_id_idx
    ON audit_events (tenant_id, created_at DESC, id DESC);

-- SQLite has no table-level write privilege that can distinguish the
-- application repository. These triggers defend the append-only invariant
-- even if code accidentally issues a direct mutation.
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
