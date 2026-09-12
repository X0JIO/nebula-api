# Commercial VPN API flow

This is the current MVP flow for selling VPN access.

## 1. Start the local stack

```bash
make up
make migrate-up
JWT_SECRET=dev-secret make run
```

The API listens on `http://localhost:8080` by default.

## 2. Create or choose a user

Register/login as usual:

```bash
curl -s -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"customer@example.com","password":"password123"}'

curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"customer@example.com","password":"password123"}'
```

Save the returned access token:

```bash
USER_TOKEN="<access token>"
```

Use an admin token for the next step. The user must have the `admin` role.

```bash
ADMIN_TOKEN="<admin access token>"
USER_ID="<customer user id>"
```

## 3. Show the paywall

Before VPN access is granted, provisioning is blocked:

```bash
curl -i -X POST http://localhost:8080/api/v1/vpn/provision \
  -H "Authorization: Bearer $USER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"protocol":"vless","name":"Laptop","platform":"windows"}'
```

Expected result:

```text
HTTP/1.1 402 Payment Required
active vpn access required
```

## 4. Grant paid VPN access

An admin grants or updates the commercial entitlement:

```bash
curl -s -X PUT "http://localhost:8080/api/v1/admin/users/$USER_ID/vpn-access" \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "plan": "pro",
    "status": "active",
    "max_devices": 3,
    "expires_at": "2026-10-12T00:00:00Z"
  }'
```

Expected response shape:

```json
{
  "id": "...",
  "user_id": "...",
  "plan": "pro",
  "status": "active",
  "max_devices": 3,
  "expires_at": "2026-10-12T00:00:00Z"
}
```

Supported plans are `starter`, `pro`, and `business`. Supported statuses are `active`, `paused`, and `cancelled`.

## 5. Provision VPN access

Now the customer can provision a VPN device and config:

```bash
curl -s -X POST http://localhost:8080/api/v1/vpn/provision \
  -H "Authorization: Bearer $USER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"protocol":"vless","name":"Laptop","platform":"windows"}'
```

Expected response shape:

```json
{
  "protocol": "vless",
  "device_id": "...",
  "uuid": "...",
  "public_key": "...",
  "short_id": "...",
  "subscription_token": "...",
  "subscription": "/api/v1/subscription/...",
  "config": "vless://..."
}
```

Provisioning also syncs the generated Xray config.

## 6. Get the subscription

Authenticated subscription:

```bash
curl -s http://localhost:8080/api/v1/vpn/subscription \
  -H "Authorization: Bearer $USER_TOKEN"
```

Public subscription by token:

```bash
SUBSCRIPTION_TOKEN="<subscription_token>"

curl -s "http://localhost:8080/api/v1/subscription/$SUBSCRIPTION_TOKEN"
curl -s "http://localhost:8080/api/v1/subscription/$SUBSCRIPTION_TOKEN/base64"
```

If the entitlement expires or is no longer active, subscription access returns `402 Payment Required`.

## 7. Device limit behavior

When `max_devices` active devices already exist, creating another device through `/vpn/provision` or `/vpn/devices` returns:

```text
HTTP/1.1 403 Forbidden
vpn device limit reached
```

Revoking or deleting a device frees a slot and syncs Xray:

```bash
DEVICE_ID="<device id>"

curl -s -X POST "http://localhost:8080/api/v1/vpn/devices/$DEVICE_ID/revoke" \
  -H "Authorization: Bearer $USER_TOKEN"

curl -s -X DELETE "http://localhost:8080/api/v1/vpn/devices/$DEVICE_ID" \
  -H "Authorization: Bearer $USER_TOKEN"
```

## What is implemented

- Commercial access is represented by `vpn_entitlements`.
- VPN provisioning and subscriptions require an active, non-expired entitlement.
- Device creation respects `max_devices`.
- Revoke/delete device triggers Xray sync.
- Xray user list only includes users with active, non-revoked device configs.

## Next commercial pieces

- Payment provider webhook that calls the entitlement upsert path.
- Public pricing/plans endpoint for apps.
- Admin endpoint to list VPN entitlements.
- Background expiry job that syncs Xray when access expires.
- Usage accounting from Xray stats.
