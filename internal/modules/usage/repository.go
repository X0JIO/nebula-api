package usage

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNoUsage = errors.New("VPN usage has not been collected yet")

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) ListActiveUUIDs(ctx context.Context) ([]string, error) {
	rows, err := r.pool.Query(ctx, `
SELECT DISTINCT vu.uuid
FROM vpn_users vu
JOIN vpn_entitlements e ON e.user_id = vu.user_id
JOIN vpn_configs vc ON vc.vpn_user_id = vu.id
LEFT JOIN vpn_devices vd ON vd.id = vc.device_id
WHERE e.status = 'active'
  AND (e.expires_at IS NULL OR e.expires_at > now())
  AND (vc.device_id IS NULL OR vd.revoked = FALSE)
ORDER BY vu.uuid`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []string{}
	for rows.Next() {
		var uuid string
		if err := rows.Scan(&uuid); err != nil {
			return nil, err
		}
		items = append(items, uuid)
	}
	return items, rows.Err()
}

func (r *Repository) Record(
	ctx context.Context,
	uuid string,
	rawUpload int64,
	rawDownload int64,
) (Totals, error) {
	if rawUpload < 0 {
		rawUpload = 0
	}
	if rawDownload < 0 {
		rawDownload = 0
	}

	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return Totals{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`, uuid); err != nil {
		return Totals{}, err
	}

	var vpnUserID string
	if err := tx.QueryRow(ctx, `SELECT id::text FROM vpn_users WHERE uuid = $1`, uuid).Scan(&vpnUserID); err != nil {
		return Totals{}, err
	}

	var previousUpload, previousDownload int64
	err = tx.QueryRow(ctx, `
SELECT last_xray_upload, last_xray_download
FROM vpn_usage_totals
WHERE vpn_user_id = $1`, vpnUserID).Scan(&previousUpload, &previousDownload)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return Totals{}, err
	}

	deltaUpload := counterDelta(previousUpload, rawUpload)
	deltaDownload := counterDelta(previousDownload, rawDownload)

	var result Totals
	err = tx.QueryRow(ctx, `
INSERT INTO vpn_usage_totals (
    vpn_user_id, upload_bytes, download_bytes,
    last_xray_upload, last_xray_download, sampled_at, updated_at
) VALUES ($1, $2, $3, $4, $5, now(), now())
ON CONFLICT (vpn_user_id) DO UPDATE
SET upload_bytes = vpn_usage_totals.upload_bytes + EXCLUDED.upload_bytes,
    download_bytes = vpn_usage_totals.download_bytes + EXCLUDED.download_bytes,
    last_xray_upload = EXCLUDED.last_xray_upload,
    last_xray_download = EXCLUDED.last_xray_download,
    sampled_at = now(),
    updated_at = now()
RETURNING upload_bytes, download_bytes, sampled_at`,
		vpnUserID,
		deltaUpload,
		deltaDownload,
		rawUpload,
		rawDownload,
	).Scan(&result.Upload, &result.Download, &result.SampledAt)
	if err != nil {
		return Totals{}, err
	}

	if _, err := tx.Exec(ctx, `
INSERT INTO vpn_usage_daily (vpn_user_id, usage_date, upload_bytes, download_bytes)
VALUES ($1, CURRENT_DATE, $2, $3)
ON CONFLICT (vpn_user_id, usage_date) DO UPDATE
SET upload_bytes = vpn_usage_daily.upload_bytes + EXCLUDED.upload_bytes,
    download_bytes = vpn_usage_daily.download_bytes + EXCLUDED.download_bytes,
    updated_at = now()`, vpnUserID, deltaUpload, deltaDownload); err != nil {
		return Totals{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return Totals{}, err
	}
	return result, nil
}

func (r *Repository) Get(ctx context.Context, uuid string) (Totals, error) {
	var result Totals
	err := r.pool.QueryRow(ctx, `
SELECT t.upload_bytes, t.download_bytes, t.sampled_at
FROM vpn_usage_totals t
JOIN vpn_users vu ON vu.id = t.vpn_user_id
WHERE vu.uuid = $1`, uuid).Scan(&result.Upload, &result.Download, &result.SampledAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Totals{}, ErrNoUsage
	}
	return result, err
}

func (r *Repository) Daily(ctx context.Context, uuid string, days int) ([]Daily, error) {
	if days <= 0 || days > 366 {
		days = 30
	}
	rows, err := r.pool.Query(ctx, `
SELECT d.usage_date, d.upload_bytes, d.download_bytes
FROM vpn_usage_daily d
JOIN vpn_users vu ON vu.id = d.vpn_user_id
WHERE vu.uuid = $1
  AND d.usage_date >= CURRENT_DATE - ($2::int - 1)
ORDER BY d.usage_date`, uuid, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []Daily{}
	for rows.Next() {
		var item Daily
		var date time.Time
		if err := rows.Scan(&date, &item.Upload, &item.Download); err != nil {
			return nil, err
		}
		item.Date = date
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *Repository) DailyTotal(ctx context.Context, days int) ([]Daily, error) {
	if days <= 0 || days > 366 {
		days = 30
	}
	rows, err := r.pool.Query(ctx, `
SELECT usage_date, SUM(upload_bytes)::bigint, SUM(download_bytes)::bigint
FROM vpn_usage_daily
WHERE usage_date >= CURRENT_DATE - ($1::int - 1)
GROUP BY usage_date
ORDER BY usage_date`, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []Daily{}
	for rows.Next() {
		var item Daily
		if err := rows.Scan(&item.Date, &item.Upload, &item.Download); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func counterDelta(previous, current int64) int64 {
	if current >= previous {
		return current - previous
	}
	return current
}
