-- +goose Up
CREATE TABLE vpn_node_metrics (
    id BIGSERIAL PRIMARY KEY,
    node_id UUID NOT NULL REFERENCES vpn_servers(id) ON DELETE CASCADE,
    cpu_percent DOUBLE PRECISION NOT NULL CHECK (cpu_percent BETWEEN 0 AND 100),
    memory_percent DOUBLE PRECISION NOT NULL CHECK (memory_percent BETWEEN 0 AND 100),
    disk_percent DOUBLE PRECISION NOT NULL CHECK (disk_percent BETWEEN 0 AND 100),
    active_sessions INTEGER NOT NULL DEFAULT 0 CHECK (active_sessions >= 0),
    network_in_bps BIGINT NOT NULL DEFAULT 0 CHECK (network_in_bps >= 0),
    network_out_bps BIGINT NOT NULL DEFAULT 0 CHECK (network_out_bps >= 0),
    collected_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_vpn_node_metrics_latest ON vpn_node_metrics(node_id, collected_at DESC);

-- +goose Down
DROP TABLE vpn_node_metrics;
