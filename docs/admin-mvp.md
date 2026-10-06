# Admin operations MVP

The production-control backend now includes node management, metrics, incident detection and reliable Telegram delivery.

## API

All endpoints require an administrator JWT.

- `GET/POST /api/v1/admin/nodes`
- `PUT/DELETE /api/v1/admin/nodes/{id}`
- `POST /api/v1/admin/nodes/{id}/metrics`
- `GET /api/v1/admin/operations`
- `GET /api/v1/admin/incidents`
- `POST /api/v1/admin/incidents/scan`
- `POST /api/v1/admin/incidents/{id}/acknowledge`

A node is offline when its latest metrics are older than 90 seconds. It is degraded when CPU, memory or disk usage reaches 90 percent. Recovery closes active incidents automatically.

## Telegram

Set `ALERTS_ENABLED=true`, `TELEGRAM_BOT_TOKEN` and `TELEGRAM_CHAT_ID`. Check credentials without printing the token:

```powershell
go run ./cmd/telegram-check
```

The API scans nodes every `ALERTS_INTERVAL` and writes notification events to a PostgreSQL outbox. Failed messages are retried with exponential backoff.

## Database

Apply Goose migrations through `20261006150000_notifications.sql` before enabling alerts. Never commit Telegram credentials to the repository.
