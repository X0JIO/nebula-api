-- +goose Up

CREATE TABLE vpn_entitlements (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    user_id UUID NOT NULL
        REFERENCES users(id)
        ON DELETE CASCADE,

    plan TEXT NOT NULL,

    status TEXT NOT NULL DEFAULT 'active',

    max_devices INTEGER NOT NULL DEFAULT 1,

    expires_at TIMESTAMPTZ NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    UNIQUE(user_id)
);

CREATE INDEX idx_vpn_entitlements_active
ON vpn_entitlements(user_id)
WHERE status = 'active';

-- +goose Down

DROP TABLE vpn_entitlements;
