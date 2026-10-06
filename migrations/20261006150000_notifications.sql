-- +goose Up
CREATE TABLE admin_notification_outbox (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    incident_id UUID REFERENCES vpn_incidents(id) ON DELETE CASCADE,
    channel TEXT NOT NULL DEFAULT 'telegram',
    event_type TEXT NOT NULL,
    payload JSONB NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'processing', 'sent', 'failed')),
    attempts INTEGER NOT NULL DEFAULT 0,
    next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_error TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    sent_at TIMESTAMPTZ,
    UNIQUE(incident_id, channel, event_type)
);
CREATE INDEX idx_admin_notification_pending ON admin_notification_outbox(status, next_attempt_at);

-- +goose Down
DROP TABLE admin_notification_outbox;
