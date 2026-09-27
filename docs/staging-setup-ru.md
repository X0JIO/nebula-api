# Подготовка staging перед интеграционными тестами

Поддерживаемая схема первого релиза: один Linux VPS, где Nebula API и Xray запускаются через systemd, а Postgres и Redis доступны только локально. Docker Compose можно использовать для БД и мониторинга, но управление Xray из соседнего контейнера пока не считается production-сценарием.

## Что нужно получить заранее

- Ubuntu 24.04/Debian 13 VPS с выделенным IPv4, минимум 2 vCPU, 2 GB RAM и 20 GB SSD.
- Домен `api.example.com`, A-запись на IPv4 VPS.
- Email для ACME-сертификата.
- Тестовые `shopId` и `secretKey` YooKassa.
- Отдельный SSH-пользователь с sudo и входом только по ключу.

## Сеть

Открыть входящие:

- `22/tcp` только с административных IP;
- `80/tcp` и `443/tcp` для Caddy/ACME/API;
- `8443/tcp` для VLESS Reality.

Postgres `5432`, Redis `6379` и Xray Stats `10085` наружу не открывать. Stats inbound генерируется с `listen: 127.0.0.1`.

## Секреты

Скопировать `deploy/systemd/nebula-api.env.example` в `/etc/nebula-api/nebula-api.env`, поставить права `600` и заполнить:

```env
APP_ENV=production
JWT_SECRET=<минимум 32 случайных байта>
POSTGRES_PASSWORD=<случайный пароль>
REDIS_PASSWORD=<случайный пароль>
ALLOWED_ORIGINS=https://api.example.com

YOOKASSA_SHOP_ID=<test-shop-id>
YOOKASSA_SECRET_KEY=<test-secret-key>
YOOKASSA_RETURN_URL=https://api.example.com/admin/
```

Webhook URL в YooKassa:

```text
https://api.example.com/api/v1/billing/webhooks/yookassa
```

Подписать события `payment.succeeded`, `payment.canceled`, `refund.succeeded`. YooKassa требует HTTPS и порт 443 или 8443. Nebula повторно получает объект платежа/возврата через API YooKassa до изменения доступа, а таблица `billing_webhook_events` обеспечивает идемпотентность и повторную обработку ошибок.

При создании платежа обязательно передавать metadata:

```json
{
  "user_id": "UUID пользователя Nebula",
  "plan_code": "starter"
}
```

## Каталоги и права

```bash
sudo install -d -o nebula -g nebula /opt/nebula-api /etc/nebula-api /etc/xray
sudo install -d -o nebula -g nebula /var/log/nebula-api /var/log/xray
sudo install -d -o postgres -g postgres -m 0700 /var/backups/nebula
```

API должен иметь право записывать `/etc/xray/config.json`, запускать `/usr/local/bin/xray` и писать Xray logs. Stats CLI обращается только к `127.0.0.1:10085`.

## Миграции

Перед запуском применить все миграции, включая:

- `20260927010000_create_vpn_usage.sql`;
- `20260927020000_create_billing_webhook_events.sql`.

## Backup

```bash
sudo cp deploy/systemd/nebula-backup.* /etc/systemd/system/
sudo cp scripts/backup-postgres.sh /opt/nebula-api/scripts/
sudo chmod 0750 /opt/nebula-api/scripts/backup-postgres.sh
sudo systemctl daemon-reload
sudo systemctl enable --now nebula-backup.timer
sudo systemctl start nebula-backup.service
sudo systemctl status nebula-backup.service
```

До тестового прогона обязательно восстановить последний `.dump` в отдельную БД и проверить количество пользователей, подписок и инвойсов.

## Monitoring

Prometheus-конфигурация лежит в `deploy/monitoring`. Endpoint `/metrics` должен быть доступен Prometheus по внутренней сети, но Caddy намеренно возвращает для него 404 снаружи.

Минимальные alerts:

- API недоступен более 2 минут;
- доля HTTP 5xx выше 5% за 10 минут;
- Xray/systemd service остановлен;
- свободно менее 15% диска;
- backup timer завершился ошибкой;
- billing webhook остаётся в `failed` после повторной обработки.

## Граница перед пунктом 7

До начала общего тестового прогона должны выполняться команды:

```bash
curl -fsS https://api.example.com/api/v1/health
curl -fsS http://127.0.0.1:8080/metrics
sudo -u nebula /usr/local/bin/xray api statsquery --server=127.0.0.1:10085 -pattern 'user>>>'
systemctl is-active nebula-api
systemctl is-active nebula-backup.timer
```

Также в админке должны открываться Xray Status/Health и 7-дневный график трафика.

## Внешние действия, которые нельзя выполнить из репозитория

- аренда VPS и выдача SSH-доступа;
- настройка DNS;
- выпуск реальных YooKassa credentials;
- добавление webhook URL в кабинете YooKassa;
- настройка канала доставки alerts;
- проверка юридических документов и требований 54-ФЗ.

После заполнения этих данных можно переходить к пункту 7: миграции на чистой staging-БД, интеграционные тесты и полный E2E с реальной тестовой оплатой.
