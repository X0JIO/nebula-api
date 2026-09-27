# Production deployment Nebula VPN

Эта инструкция описывает минимальный production deployment для Nebula API перед запуском коммерческого VPN.

## Вариант A: Docker Compose

Подходит для быстрого VPS-деплоя API + Postgres + Redis.

### 1. Подготовить `.env.production`

Создай файл:

```bash
cp .env.example .env.production
```

Обязательно замени:

```env
APP_ENV=production
POSTGRES_PASSWORD=<strong-db-password>
JWT_SECRET=<strong-random-secret>

XRAY_ENABLED=true
XRAY_BINARY_PATH=/usr/local/bin/xray
XRAY_CONFIG_PATH=/etc/xray/config.json
XRAY_WORKING_DIR=/etc/xray
XRAY_API_URL=http://127.0.0.1:10085
XRAY_API_KEY=<if-used>
XRAY_ENTITLEMENT_SYNC_INTERVAL=1m
XRAY_USAGE_SYNC_INTERVAL=1m
```

Для Docker Compose `POSTGRES_HOST` и `REDIS_HOST` переопределяются на `postgres` и `redis`.

### 2. Поднять сервисы

```bash
make prod-up
```

Или напрямую:

```bash
docker compose -f docker-compose.prod.yml up -d --build
```

В production лучше запускать с явным env-файлом, чтобы Compose не подхватил локальный `.env`:

```bash
docker compose --env-file .env.production -f docker-compose.prod.yml up -d --build
```

### 3. Применить миграции

Сейчас миграции запускаются отдельной командой с машины, где есть `goose`:

```bash
goose -dir migrations postgres "postgres://nebula:<password>@localhost:5432/nebula?sslmode=disable" up
```

Если Postgres не проброшен наружу, выполни миграции из временного контейнера/runner или открой порт только на время обслуживания.

### 4. Проверить API

```bash
curl http://localhost:8080/api/v1/health
```

Админка:

```text
http://<server>:8080/admin/
```

## Вариант B: systemd на Linux VPS

Подходит, если Postgres/Redis/Xray установлены на хосте.

### 1. Собрать бинарник

```bash
go build -o nebula-api ./cmd/api
```

Скопировать:

```bash
sudo mkdir -p /opt/nebula-api /etc/nebula-api /var/lib/nebula-api /var/log/nebula-api
sudo cp nebula-api /opt/nebula-api/nebula-api
sudo cp -r web /opt/nebula-api/web
sudo cp deploy/systemd/nebula-api.env.example /etc/nebula-api/nebula-api.env
```

Отредактировать:

```bash
sudo nano /etc/nebula-api/nebula-api.env
```

### 2. Пользователь сервиса

```bash
sudo useradd --system --home /opt/nebula-api --shell /usr/sbin/nologin nebula
sudo chown -R nebula:nebula /opt/nebula-api /var/lib/nebula-api /var/log/nebula-api
```

Если API должен писать `/etc/xray/config.json`, дай права на директорию:

```bash
sudo mkdir -p /etc/xray
sudo chown -R nebula:nebula /etc/xray
```

### 3. Установить unit

```bash
sudo cp deploy/systemd/nebula-api.service /etc/systemd/system/nebula-api.service
sudo systemctl daemon-reload
sudo systemctl enable nebula-api
sudo systemctl start nebula-api
```

Проверка:

```bash
sudo systemctl status nebula-api
journalctl -u nebula-api -f
```

## Reverse proxy и HTTPS

Перед production-доступом поставь Caddy/Nginx/Traefik и HTTPS.

Пример Caddy:

```caddyfile
api.example.com {
    reverse_proxy 127.0.0.1:8080
}
```

После этого BaseUrl для smoke test:

```powershell
.\scripts\smoke-vpn.ps1 -BaseUrl "https://api.example.com/api/v1"
```

## Firewall

Открой:

- `443/tcp` для HTTPS API/admin;
- VPN порт Xray, например `8443/tcp`.

Не открывай Postgres/Redis наружу.

## Production checklist

- [ ] `.env.production` или `/etc/nebula-api/nebula-api.env` заполнен сильными секретами.
- [ ] Postgres backup настроен: [backup-restore-ru.md](backup-restore-ru.md).
- [ ] HTTPS включён.
- [ ] Xray config path writable для API.
- [ ] Xray VPN порт открыт.
- [ ] Админ создан и имеет role `admin`.
- [ ] `POST /api/v1/xray/deploy-reload` проходит.
- [ ] `scripts/smoke-vpn.ps1` проходит.
- [ ] Второе устройство подключается по subscription/config.

## Команды обслуживания

Docker:

```bash
make prod-logs
make prod-down
make prod-up
```

systemd:

```bash
sudo systemctl restart nebula-api
journalctl -u nebula-api -f
```
