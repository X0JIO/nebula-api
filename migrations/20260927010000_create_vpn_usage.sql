-- +goose Up
CREATE TABLE vpn_usage_totals (
    vpn_user_id UUID PRIMARY KEY REFERENCES vpn_users(id) ON DELETE CASCADE,
    upload_bytes BIGINT NOT NULL DEFAULT 0 CHECK (upload_bytes >= 0),
    download_bytes BIGINT NOT NULL DEFAULT 0 CHECK (download_bytes >= 0),
    last_xray_upload BIGINT NOT NULL DEFAULT 0 CHECK (last_xray_upload >= 0),
    last_xray_download BIGINT NOT NULL DEFAULT 0 CHECK (last_xray_download >= 0),
    sampled_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE vpn_usage_daily (
    vpn_user_id UUID NOT NULL REFERENCES vpn_users(id) ON DELETE CASCADE,
    usage_date DATE NOT NULL,
    upload_bytes BIGINT NOT NULL DEFAULT 0 CHECK (upload_bytes >= 0),
    download_bytes BIGINT NOT NULL DEFAULT 0 CHECK (download_bytes >= 0),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (vpn_user_id, usage_date)
);

CREATE INDEX idx_vpn_usage_daily_date
ON vpn_usage_daily(usage_date DESC);

-- +goose Down
DROP TABLE vpn_usage_daily;
DROP TABLE vpn_usage_totals;
