-- name: ListAdminVPNEntitlements :many
SELECT
    e.id,
    e.user_id,
    u.email,
    e.plan,
    e.status,
    e.max_devices,
    e.expires_at,
    e.created_at,
    e.updated_at,
    vu.uuid,
    COALESCE(
        COUNT(vd.id) FILTER (WHERE vd.revoked = FALSE),
        0
    )::bigint AS active_devices
FROM vpn_entitlements e
JOIN users u ON u.id = e.user_id
LEFT JOIN vpn_users vu ON vu.user_id = e.user_id
LEFT JOIN vpn_devices vd ON vd.vpn_user_id = vu.id
GROUP BY
    e.id,
    e.user_id,
    u.email,
    e.plan,
    e.status,
    e.max_devices,
    e.expires_at,
    e.created_at,
    e.updated_at,
    vu.uuid
ORDER BY e.updated_at DESC;
