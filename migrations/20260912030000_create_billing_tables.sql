-- +goose Up
CREATE TABLE billing_plans (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    price_cents BIGINT NOT NULL,
    currency TEXT NOT NULL DEFAULT 'RUB',
    interval TEXT NOT NULL CHECK (interval IN ('month', 'year')),
    max_devices INT NOT NULL,
    active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE billing_subscriptions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    plan_id UUID NOT NULL REFERENCES billing_plans(id),
    status TEXT NOT NULL CHECK (status IN ('trialing', 'active', 'past_due', 'paused', 'cancelled')),
    provider TEXT NOT NULL DEFAULT 'manual',
    provider_subscription_id TEXT NOT NULL DEFAULT '',
    current_period_start TIMESTAMPTZ NOT NULL DEFAULT now(),
    current_period_end TIMESTAMPTZ,
    cancel_at_period_end BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX idx_billing_subscriptions_user_active
ON billing_subscriptions(user_id)
WHERE status IN ('trialing', 'active', 'past_due', 'paused');

CREATE INDEX idx_billing_subscriptions_user
ON billing_subscriptions(user_id);

CREATE TABLE billing_invoices (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    subscription_id UUID REFERENCES billing_subscriptions(id) ON DELETE SET NULL,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    provider TEXT NOT NULL DEFAULT 'manual',
    provider_invoice_id TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL CHECK (status IN ('draft', 'open', 'paid', 'void', 'failed')),
    amount_cents BIGINT NOT NULL,
    currency TEXT NOT NULL DEFAULT 'RUB',
    paid_at TIMESTAMPTZ,
    due_at TIMESTAMPTZ,
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_billing_invoices_user
ON billing_invoices(user_id, created_at DESC);

INSERT INTO billing_plans (
    code,
    name,
    description,
    price_cents,
    currency,
    interval,
    max_devices
) VALUES
    ('starter', 'Starter', 'Personal VPN access for one device.', 29900, 'RUB', 'month', 1),
    ('pro', 'Pro', 'VPN access for everyday multi-device use.', 59900, 'RUB', 'month', 3),
    ('business', 'Business', 'Team-ready VPN access with expanded device limit.', 149900, 'RUB', 'month', 10)
ON CONFLICT (code) DO NOTHING;

-- +goose Down
DROP TABLE billing_invoices;
DROP TABLE billing_subscriptions;
DROP TABLE billing_plans;
