-- +goose Up

CREATE TABLE admin_audit_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    actor_user_id UUID NULL
        REFERENCES users(id)
        ON DELETE SET NULL,

    action TEXT NOT NULL,

    target_type TEXT NOT NULL,

    target_id UUID NULL,

    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_admin_audit_logs_created_at
ON admin_audit_logs(created_at DESC);

CREATE INDEX idx_admin_audit_logs_actor
ON admin_audit_logs(actor_user_id);

-- +goose Down

DROP TABLE admin_audit_logs;
