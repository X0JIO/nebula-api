-- name: CreateVPNUser :one
INSERT INTO vpn_users (
    user_id,
    uuid,
    private_key,
    public_key,
    short_id,
    subscription_token
)
VALUES (
    $1,$2,$3,$4,$5,$6
)
RETURNING *;

-- name: GetVPNUserByUserID :one
SELECT *
FROM vpn_users
WHERE user_id=$1;

-- name: GetVPNUserBySubscription :one
SELECT *
FROM vpn_users
WHERE subscription_token=$1;

-- name: RotateVPNSubscriptionToken :one
UPDATE vpn_users
SET subscription_token = $2
WHERE user_id = $1
RETURNING *;

-- name: SaveVPNConfig :one
INSERT INTO vpn_configs(
    vpn_user_id,
    device_id,
    protocol,
    config
)
VALUES(
    $1,
    $2,
    $3,
    $4
)
ON CONFLICT(vpn_user_id, device_id, protocol)
DO UPDATE
SET config = EXCLUDED.config
RETURNING id, vpn_user_id, device_id, protocol, config, created_at;

-- name: ListVPNConfigs :many
SELECT *
FROM vpn_configs
WHERE vpn_user_id=$1;

-- name: DeleteVPNConfig :exec

DELETE
FROM vpn_configs
WHERE id=$1;

-- name: GetVPNConfig :one

SELECT *
FROM vpn_configs
WHERE id=$1;

-- name: DeleteVPNUser :exec
DELETE
FROM vpn_users
WHERE user_id = $1;

-- name: DeleteVPNConfigsByUser :exec
DELETE
FROM vpn_configs
WHERE vpn_user_id = $1;

-- name: DeleteVPNConfigsByDevice :exec
DELETE
FROM vpn_configs
WHERE device_id = $1;

-- name: ListVPNUsers :many
SELECT *
FROM vpn_users
WHERE EXISTS (
    SELECT 1
    FROM vpn_configs
    JOIN vpn_devices ON vpn_devices.id = vpn_configs.device_id
    WHERE vpn_configs.vpn_user_id = vpn_users.id
    AND vpn_devices.revoked = FALSE
)
AND EXISTS (
    SELECT 1
    FROM vpn_entitlements
    WHERE vpn_entitlements.user_id = vpn_users.user_id
    AND vpn_entitlements.status = 'active'
    AND (
        vpn_entitlements.expires_at IS NULL
        OR vpn_entitlements.expires_at > now()
    )
);
