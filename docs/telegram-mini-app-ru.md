# Telegram-бот и Mini App

## Возможности

- структурированные уведомления об offline/degraded узлах и восстановлении;
- имя и ID узла, тип и критичность события, CPU/RAM/disk, число сессий и время;
- кнопка открытия панели из уведомления;
- просмотр узлов, метрик и активных инцидентов;
- подтверждение инцидента и ручная проверка;
- переключение режима узла: active, maintenance, drain, disabled;
- аудит управляющих действий.

Бот обрабатывает команды:

- `/start` и `/help` — меню и кнопка панели;
- `/status` — состояние всех узлов;
- `/incidents` — активные инциденты;
- `/scan` — немедленная проверка инфраструктуры.

Команды принимаются только от пользователей из `TELEGRAM_USER_IDS`. Все добавленные пользователи имеют полный доступ к командам и Mini App и получают уведомления. При старте API бот автоматически настраивает menu button, если задан корректный `TELEGRAM_MINI_APP_URL`.

## Безопасность

Mini App отправляет `Telegram.WebApp.initData` в заголовке `X-Telegram-Init-Data`. API проверяет HMAC-SHA-256 подпись, срок данных и Telegram user ID. Значения из `initDataUnsafe` не используются. JWT и токен бота в браузер не передаются.

## Настройка

Mini App требует публичный HTTPS URL. Локальный `http://localhost` подходит только для просмотра интерфейса в браузере, но не для запуска внутри Telegram.

```env
ALERTS_ENABLED=true
TELEGRAM_BOT_TOKEN=token-from-botfather
TELEGRAM_USER_IDS=810974295,SECOND_USER_ID
TELEGRAM_AUTO_ENROLL=true
TELEGRAM_MINI_APP_URL=https://vpn.example.com/telegram/
TELEGRAM_INIT_DATA_MAX_AGE=10m
```

Несколько начальных пользователей можно указать через запятую в `TELEGRAM_USER_IDS`. Разделения ролей нет: каждый пользователь может управлять системой через команды и Mini App и получает серверные уведомления.

При `TELEGRAM_AUTO_ENROLL=true` пользователь автоматически сохраняется в PostgreSQL после команды `/start`, сразу получает полный доступ и начинает получать уведомления. Перед первым запуском примените миграции. Этот режим следует включать только для закрытого бота: любой человек, нашедший бота, сможет получить административный доступ командой `/start`.

Старые `TELEGRAM_ADMIN_IDS`, `TELEGRAM_CHAT_IDS` и `TELEGRAM_CHAT_ID` временно поддерживаются для бесшовного обновления, но в новой конфигурации использовать их не нужно.

В `@BotFather` откройте `/mybots`, выберите бота, затем **Bot Settings → Menu Button → Configure menu button** и укажите тот же HTTPS URL. После сборки frontend и перезапуска API панель будет доступна из меню бота и из новых incident-уведомлений.

```powershell
make admin-build
go run ./cmd/api
```

Для проверки backend:

```powershell
go test ./...
make smoke
```
