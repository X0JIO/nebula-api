# Коммерческий VPN: инструкция для backend и будущей админ-панели

Документ описывает текущий рабочий сценарий VPN API до этапа графической админ-панели.

## Что уже умеет backend

- Админ выдаёт пользователю VPN-доступ через entitlement.
- Пользователь без активного доступа не может получить VPN-конфиг или subscription.
- У каждого тарифа есть лимит активных устройств.
- При выдаче, паузе, отмене доступа, revoke/delete устройства пересобирается Xray config.
- Xray roster включает только пользователей с активным, не истёкшим доступом и активными device configs.
- Фоновый worker переводит истёкший доступ в `expired` и обновляет Xray roster. Интервал задаётся `XRAY_ENTITLEMENT_SYNC_INTERVAL`.
- Xray traffic сохраняется накопительно в `vpn_usage_totals` и по дням в `vpn_usage_daily`; интервал сбора задаётся `XRAY_USAGE_SYNC_INTERVAL`.
- Для будущей панели есть API со списком VPN-пользователей и агрегированной нагрузкой.

## Локальный запуск

```bash
make up
make migrate-up
JWT_SECRET=dev-secret make run
```

По умолчанию API доступен на `http://localhost:8080`.

Минимальная графическая админ-панель доступна на:

```text
http://localhost:8080/admin/
```

Она использует тот же API, что описан ниже: логин администратора, сводка VPN, таблица пользователей, выдача доступа и действия `pause`, `resume`, `cancel`.

Для проверки реального Xray-узла в админке есть:

- блок `Xray` с кнопками `Status`, `Health`, `Version`, `Validate`, `Deploy + Reload`;
- блок `Полевой тест`, где можно получить user token обычного пользователя, выполнить provision устройства и получить subscription/config.

## 1. Регистрация и логин пользователя

```bash
curl -s -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"customer@example.com","password":"password123"}'

curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"customer@example.com","password":"password123"}'
```

Сохрани access token пользователя:

```bash
USER_TOKEN="<access token пользователя>"
USER_ID="<id пользователя>"
```

Для админских методов нужен токен пользователя с ролью `admin`:

```bash
ADMIN_TOKEN="<access token администратора>"
```

## 2. Проверка paywall

До выдачи доступа пользователь не должен получить VPN:

```bash
curl -i -X POST http://localhost:8080/api/v1/vpn/provision \
  -H "Authorization: Bearer $USER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"protocol":"vless","name":"Laptop","platform":"windows"}'
```

Ожидаемый ответ:

```text
HTTP/1.1 402 Payment Required
active vpn access required
```

## 3. Выдача VPN-доступа админом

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

Тарифы: `starter`, `pro`, `business`.

Статусы: `active`, `paused`, `cancelled`.

После изменения доступа backend запускает Xray sync. Если статус поставить `paused` или `cancelled`, пользователь будет убран из Xray roster.

Для UI есть отдельные action endpoints:

```bash
curl -s -X POST "http://localhost:8080/api/v1/admin/users/$USER_ID/vpn-access/pause" \
  -H "Authorization: Bearer $ADMIN_TOKEN"

curl -s -X POST "http://localhost:8080/api/v1/admin/users/$USER_ID/vpn-access/resume" \
  -H "Authorization: Bearer $ADMIN_TOKEN"

curl -s -X POST "http://localhost:8080/api/v1/admin/users/$USER_ID/vpn-access/cancel" \
  -H "Authorization: Bearer $ADMIN_TOKEN"
```

Каждое действие возвращает обновлённый entitlement и запускает Xray sync.

## 4. Provision VPN-конфига

```bash
curl -s -X POST http://localhost:8080/api/v1/vpn/provision \
  -H "Authorization: Bearer $USER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"protocol":"vless","name":"Laptop","platform":"windows"}'
```

Ответ содержит:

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

## 5. Subscription

Авторизованный subscription:

```bash
curl -s http://localhost:8080/api/v1/vpn/subscription \
  -H "Authorization: Bearer $USER_TOKEN"
```

Публичная ссылка по токену:

```bash
SUBSCRIPTION_TOKEN="<subscription_token>"

curl -s "http://localhost:8080/api/v1/subscription/$SUBSCRIPTION_TOKEN"
curl -s "http://localhost:8080/api/v1/subscription/$SUBSCRIPTION_TOKEN/base64"
```

Если доступ истёк или выключен, subscription вернёт `402 Payment Required`.

## 6. Лимит устройств

Если у пользователя уже есть максимум активных устройств, `/vpn/provision` и `/vpn/devices` вернут:

```text
HTTP/1.1 403 Forbidden
vpn device limit reached
```

Освободить слот можно через revoke или delete:

```bash
DEVICE_ID="<device id>"

curl -s -X POST "http://localhost:8080/api/v1/vpn/devices/$DEVICE_ID/revoke" \
  -H "Authorization: Bearer $USER_TOKEN"

curl -s -X DELETE "http://localhost:8080/api/v1/vpn/devices/$DEVICE_ID" \
  -H "Authorization: Bearer $USER_TOKEN"
```

Обе операции запускают Xray sync.

## 7. API для будущей графической админ-панели

Эти endpoints уже подключены к странице `/admin/`.

Сводка для карточек dashboard:

```bash
curl -s http://localhost:8080/api/v1/admin/vpn/dashboard \
  -H "Authorization: Bearer $ADMIN_TOKEN"
```

Ответ:

```json
{
  "entitlements": 10,
  "active": 8,
  "paused": 1,
  "cancelled": 1,
  "expired": 0,
  "active_devices": 12,
  "device_limit": 30,
  "upload": 123456,
  "download": 456789,
  "traffic": 580245,
  "stats_unavailable": 0
}
```

Таблица пользователей VPN:

```bash
curl -s http://localhost:8080/api/v1/admin/vpn/entitlements \
  -H "Authorization: Bearer $ADMIN_TOKEN"
```

Элементы ответа:

```json
{
  "id": "...",
  "user_id": "...",
  "email": "customer@example.com",
  "plan": "pro",
  "status": "active",
  "max_devices": 3,
  "active_devices": 1,
  "uuid": "...",
  "upload": 123456,
  "download": 456789,
  "traffic": 580245,
  "expires_at": "2026-10-12T00:00:00Z",
  "created_at": "...",
  "updated_at": "..."
}
```

Если Xray stats недоступны для конкретного пользователя, поле `stats_error` будет заполнено, а общий dashboard увеличит `stats_unavailable`.

## Что делать следующим шагом

- Production deployment: [production-deploy-ru.md](production-deploy-ru.md).
- Перед деплоем или после изменений запускай smoke test: [production-smoke-test-ru.md](production-smoke-test-ru.md).
- Добавить webhook от платёжного провайдера, который будет обновлять entitlement.
- Добавить webhook реального платёжного провайдера и обработку повторных событий.

## Проверка автоматического истечения доступа

1. В `.env` временно установи `XRAY_ENTITLEMENT_SYNC_INTERVAL=10s` и перезапусти API.
2. Выдай тестовому пользователю доступ с `expires_at` на 1-2 минуты вперёд.
3. Подключи устройство и убедись, что трафик идёт.
4. После истечения срока подожди не более 10 секунд.
5. В списке доступов статус пользователя должен стать `expired`, а в Xray config пользователь должен исчезнуть.
6. Новая выдача конфига этому пользователю должна вернуть ошибку отсутствия активного VPN-доступа.

Для production верни интервал `1m`. Worker выполняет проверку сразу при старте API и затем по заданному интервалу.
