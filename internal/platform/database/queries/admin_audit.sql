-- name: CreateAdminAuditLog :one
INSERT INTO admin_audit_logs (
    actor_user_id,
    action,
    target_type,
    target_id,
    metadata
)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5
)
RETURNING *;

-- name: ListAdminAuditLogs :many
SELECT *
FROM admin_audit_logs
ORDER BY created_at DESC
LIMIT $1;
