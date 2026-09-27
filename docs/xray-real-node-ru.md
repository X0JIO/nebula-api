# Xray на реальном узле: проверка deploy/reload и тест второго устройства

Эта инструкция описывает порядок запуска Nebula API с реальным Xray, выдачи тестового VPN-доступа через админку и проверки подключения со второго устройства.

## 1. Что должно быть на узле

- Рабочий Postgres и Redis.
- Бинарник Xray на сервере.
- Доступный публичный IP или домен.
- Открытый входящий TCP-порт, который указан в активном VPN server config.
- Админский пользователь в Nebula API.

## 2. Переменные окружения

Минимальный набор для API:

```powershell
$env:APP_NAME="nebula-api"
$env:JWT_SECRET="<strong-secret>"

$env:POSTGRES_HOST="localhost"
$env:POSTGRES_PORT="5432"
$env:POSTGRES_DB="nebula"
$env:POSTGRES_USER="nebula"
$env:POSTGRES_PASSWORD="nebula"

$env:REDIS_HOST="localhost"
$env:REDIS_PORT="6379"

$env:XRAY_ENABLED="true"
$env:XRAY_BINARY_PATH="C:\xray\xray.exe"
$env:XRAY_CONFIG_PATH="C:\xray\config.json"
$env:XRAY_WORKING_DIR="C:\xray"

# Если используется внешний Xray API/control plane:
$env:XRAY_API_URL="http://127.0.0.1:10085"
$env:XRAY_API_KEY="<optional-api-key>"
```

Для Linux синтаксис будет обычный:

```bash
export APP_NAME=nebula-api
export JWT_SECRET="<strong-secret>"
export XRAY_ENABLED=true
export XRAY_BINARY_PATH=/usr/local/bin/xray
export XRAY_CONFIG_PATH=/etc/xray/config.json
export XRAY_WORKING_DIR=/etc/xray
```

## 3. Открыть порт

Порт должен совпадать с активным VPN server в админском API. Например, если сервер использует `8443`.

Windows PowerShell от администратора:

```powershell
New-NetFirewallRule `
  -DisplayName "Nebula Xray 8443" `
  -Direction Inbound `
  -Protocol TCP `
  -LocalPort 8443 `
  -Action Allow
```

Linux `ufw`:

```bash
sudo ufw allow 8443/tcp
```

Также проверь security group / firewall у хостинг-провайдера.

## 4. Запуск API

```powershell
make migrate-up
go run ./cmd/api
```

Проверка:

```powershell
curl http://localhost:8080/api/v1/health
```

Админка:

```text
http://localhost:8080/admin/
```

## 5. Настроить активный VPN server

Через API или админский tooling создай VPN server и активируй его:

```bash
curl -s -X POST http://localhost:8080/api/v1/admin/vpn/servers/ \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "primary",
    "host": "vpn.example.com",
    "port": 8443,
    "country": "NL",
    "status": "active",
    "capacity": 1000
  }'
```

Если server уже создан:

```bash
curl -s -X POST "http://localhost:8080/api/v1/admin/vpn/servers/$SERVER_ID/activate" \
  -H "Authorization: Bearer $ADMIN_TOKEN"
```

## 6. Deploy и reload Xray

В админке `/admin/` это можно сделать кнопкой `Deploy + Reload` в блоке `Xray`. Там же есть кнопки:

- `Status`
- `Health`
- `Version`
- `Validate`

Через curl:

Сгенерировать и записать Xray config:

```bash
curl -i -X POST http://localhost:8080/api/v1/xray/deploy \
  -H "Authorization: Bearer $ADMIN_TOKEN"
```

Сгенерировать config и применить reload:

```bash
curl -i -X POST http://localhost:8080/api/v1/xray/deploy-reload \
  -H "Authorization: Bearer $ADMIN_TOKEN"
```

Проверки:

```bash
curl -s http://localhost:8080/api/v1/xray/status \
  -H "Authorization: Bearer $ADMIN_TOKEN"

curl -s http://localhost:8080/api/v1/xray/health \
  -H "Authorization: Bearer $ADMIN_TOKEN"

curl -i http://localhost:8080/api/v1/xray/validate \
  -H "Authorization: Bearer $ADMIN_TOKEN"
```

## 7. Создать тестового пользователя через админку

1. Открой `http://localhost:8080/admin/`.
2. Войди админом.
3. Найди или создай обычного пользователя.
4. В форме “Выдать или обновить VPN” укажи:
   - `User ID`
   - `plan`: `pro`
   - `status`: `active`
   - `max_devices`: `2`
   - `expires_at`: будущая дата
5. Нажми “Сохранить доступ”.

После сохранения Nebula API запустит Xray sync.

## 8. Provision config для первого устройства

В админке это можно сделать в блоке `Полевой тест`:

1. Ввести email/password обычного пользователя.
2. Нажать `Получить user token`.
3. Выбрать имя устройства, платформу и protocol.
4. Нажать `Provision device`.
5. Скопировать `config` или `subscription_token` из результата.

Через curl:

Выполни login обычным пользователем и сохрани `USER_TOKEN`.

```bash
curl -s -X POST http://localhost:8080/api/v1/vpn/provision \
  -H "Authorization: Bearer $USER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"protocol":"vless","name":"Laptop","platform":"windows"}'
```

Сохрани поля:

- `device_id`
- `subscription_token`
- `config`

## 9. Подключить второе устройство

Так как `max_devices = 2`, второе устройство должно пройти:

```bash
curl -s -X POST http://localhost:8080/api/v1/vpn/provision \
  -H "Authorization: Bearer $USER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"protocol":"vless","name":"Phone","platform":"ios"}'
```

Третье устройство должно получить:

```text
HTTP/1.1 403 Forbidden
vpn device limit reached
```

## 10. Проверить subscription на телефоне

Открой на втором устройстве:

```text
http://<api-host>:8080/api/v1/subscription/<subscription_token>
```

Или Base64:

```text
http://<api-host>:8080/api/v1/subscription/<subscription_token>/base64
```

Импортируй ссылку в клиент, который поддерживает Xray/VLESS Reality.

## 11. Проверить нагрузку в админке

После подключения второго устройства:

1. Открой `/admin/`.
2. Нажми “Обновить”.
3. Проверь:
   - active devices
   - traffic
   - stats offline

Если `stats_error` заполнен, значит Xray stats API недоступен или не настроен.

## Частые проблемы

### API не стартует

Проверь Postgres:

```bash
docker compose ps
```

### Config записался, но Xray не применился

Проверь:

```bash
curl -i -X POST http://localhost:8080/api/v1/xray/deploy-reload \
  -H "Authorization: Bearer $ADMIN_TOKEN"
```

И логи Xray.

### Второе устройство не подключается

Проверь:

- открыт ли порт Xray;
- совпадает ли `host` и `port` активного VPN server;
- не истёк ли entitlement;
- есть ли пользователь в `/admin/vpn/entitlements`;
- возвращает ли `/api/v1/subscription/<token>` актуальный config.
