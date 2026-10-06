-- +goose Up
CREATE TABLE vpn_incidents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    node_id UUID NOT NULL REFERENCES vpn_servers(id) ON DELETE CASCADE,
    kind TEXT NOT NULL,
    severity TEXT NOT NULL CHECK (severity IN ('warning', 'critical')),
    status TEXT NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'acknowledged', 'resolved')),
    message TEXT NOT NULL,
    opened_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    acknowledged_at TIMESTAMPTZ,
    acknowledged_by UUID REFERENCES users(id) ON DELETE SET NULL,
    resolved_at TIMESTAMPTZ
);
CREATE UNIQUE INDEX idx_vpn_incidents_open ON vpn_incidents(node_id, kind) WHERE status <> 'resolved';
CREATE INDEX idx_vpn_incidents_recent ON vpn_incidents(opened_at DESC);

-- +goose Down
DROP TABLE vpn_incidents;
