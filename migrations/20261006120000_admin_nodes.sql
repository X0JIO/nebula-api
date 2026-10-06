-- +goose Up
ALTER TABLE vpn_servers
    ADD COLUMN IF NOT EXISTS city TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS provider TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS weight INTEGER NOT NULL DEFAULT 100,
    ADD COLUMN IF NOT EXISTS visibility TEXT NOT NULL DEFAULT 'public',
    ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT now();

ALTER TABLE vpn_servers DROP CONSTRAINT IF EXISTS vpn_servers_status_check;
ALTER TABLE vpn_servers ADD CONSTRAINT vpn_servers_status_check
    CHECK (status IN ('active', 'maintenance', 'drain', 'disabled', 'inactive'));
ALTER TABLE vpn_servers ADD CONSTRAINT vpn_servers_visibility_check
    CHECK (visibility IN ('public', 'hidden', 'premium'));
ALTER TABLE vpn_servers ADD CONSTRAINT vpn_servers_weight_check CHECK (weight BETWEEN 1 AND 10000);

-- +goose Down
ALTER TABLE vpn_servers DROP CONSTRAINT IF EXISTS vpn_servers_weight_check;
ALTER TABLE vpn_servers DROP CONSTRAINT IF EXISTS vpn_servers_visibility_check;
ALTER TABLE vpn_servers DROP CONSTRAINT IF EXISTS vpn_servers_status_check;
ALTER TABLE vpn_servers DROP COLUMN IF EXISTS updated_at;
ALTER TABLE vpn_servers DROP COLUMN IF EXISTS visibility;
ALTER TABLE vpn_servers DROP COLUMN IF EXISTS weight;
ALTER TABLE vpn_servers DROP COLUMN IF EXISTS provider;
ALTER TABLE vpn_servers DROP COLUMN IF EXISTS city;
