# Billing-контур для коммерческого VPN

Этот слой хранит тарифы, подписки и инвойсы. Сейчас он рассчитан на ручную админскую активацию и будущую интеграцию webhook от платёжного провайдера.

## Миграции

```powershell
goose -dir migrations postgres "postgres://nebula:nebula@localhost:5432/nebula?sslmode=disable" up
```

Миграция создаёт:

- `billing_plans`
- `billing_subscriptions`
- `billing_invoices`

И сразу добавляет тарифы:

- `starter`: 1 устройство
- `pro`: 3 устройства
- `business`: 10 устройств

## Публичный список тарифов

```powershell
curl http://localhost:8080/api/v1/billing/plans
```

Этот endpoint можно использовать в будущей клиентской витрине тарифов.

## Админский список тарифов

```powershell
curl http://localhost:8080/api/v1/admin/billing/plans `
  -H "Authorization: Bearer <ADMIN_TOKEN>"
```

## Создать подписку вручную

```powershell
curl -X POST http://localhost:8080/api/v1/admin/billing/subscriptions `
  -H "Authorization: Bearer <ADMIN_TOKEN>" `
  -H "Content-Type: application/json" `
  -d '{
    "user_id": "<USER_ID>",
    "plan_code": "pro",
    "status": "active",
    "provider": "manual",
    "create_paid_invoice": true
  }'
```

После создания подписки API автоматически обновляет `vpn_entitlements`: тариф, статус, лимит устройств и срок действия. То есть пользователь сразу получает коммерческий VPN-доступ.

## Список подписок

```powershell
curl http://localhost:8080/api/v1/admin/billing/subscriptions `
  -H "Authorization: Bearer <ADMIN_TOKEN>"
```

## Создать инвойс вручную

```powershell
curl -X POST http://localhost:8080/api/v1/admin/billing/invoices `
  -H "Authorization: Bearer <ADMIN_TOKEN>" `
  -H "Content-Type: application/json" `
  -d '{
    "user_id": "<USER_ID>",
    "status": "paid",
    "amount_cents": 59900,
    "currency": "RUB",
    "provider": "manual",
    "metadata": {
      "note": "manual payment"
    }
  }'
```

## Список инвойсов

```powershell
curl "http://localhost:8080/api/v1/admin/billing/invoices?limit=50" `
  -H "Authorization: Bearer <ADMIN_TOKEN>"
```

По конкретному пользователю:

```powershell
curl "http://localhost:8080/api/v1/admin/billing/invoices?user_id=<USER_ID>" `
  -H "Authorization: Bearer <ADMIN_TOKEN>"
```

## YooKassa webhook

Создание checkout выполняет авторизованный пользователь:

```powershell
curl -X POST http://localhost:8080/api/v1/billing/checkout `
  -H "Authorization: Bearer <USER_TOKEN>" `
  -H "Content-Type: application/json" `
  -d '{"plan_code":"starter"}'
```

Ответ содержит `payment_id` и `confirmation_url`. После оплаты YooKassa вызывает webhook, инвойс становится `paid`, подписка активируется и Xray roster синхронизируется.

Endpoint:

```text
POST /api/v1/billing/webhooks/yookassa
```

Настройка и обязательная metadata описаны в [staging-setup-ru.md](staging-setup-ru.md). Обработчик повторно проверяет объект через YooKassa API, хранит события идемпотентно и поддерживает `payment.succeeded`, `payment.canceled`, `refund.succeeded`.

Официальная документация: https://yookassa.ru/developers/using-api/webhooks
