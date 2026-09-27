-- name: UpsertVPNEntitlement :one
INSERT INTO vpn_entitlements (
    user_id,
    plan,
    status,
    max_devices,
    expires_at
)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5
)
ON CONFLICT(user_id)
DO UPDATE
SET plan = EXCLUDED.plan,
    status = EXCLUDED.status,
    max_devices = EXCLUDED.max_devices,
    expires_at = EXCLUDED.expires_at,
    updated_at = now()
RETURNING *;

-- name: GetActiveVPNEntitlement :one
SELECT *
FROM vpn_entitlements
WHERE user_id = $1
AND status = 'active'
AND (expires_at IS NULL OR expires_at > now())
LIMIT 1;

-- name: GetVPNEntitlementByUserID :one
SELECT *
FROM vpn_entitlements
WHERE user_id = $1
LIMIT 1;

-- name: UpdateVPNEntitlementStatus :one
UPDATE vpn_entitlements
SET status = $2,
    updated_at = now()
WHERE user_id = $1
RETURNING *;

-- name: ExpireVPNEntitlements :execrows
UPDATE vpn_entitlements
SET status = 'expired',
    updated_at = now()
WHERE status = 'active'
  AND expires_at IS NOT NULL
  AND expires_at <= now();

-- name: CountActiveVPNDevices :one
SELECT COUNT(*)
FROM vpn_devices
JOIN vpn_users ON vpn_users.id = vpn_devices.vpn_user_id
WHERE vpn_users.user_id = $1
AND vpn_devices.revoked = FALSE;
