# Production smoke test для Nebula VPN

Этот smoke test проверяет основной путь перед выпуском или после деплоя:

1. API health.
2. Логин администратора.
3. Регистрация или повторное использование тестового пользователя.
4. Логин тестового пользователя.
5. Выдача VPN-доступа.
6. Опциональный Xray `deploy-reload`.
7. Provision двух устройств.
8. Проверка, что третье устройство блокируется лимитом.
9. Проверка subscription.
10. Проверка admin dashboard.

## Запуск локально без Xray

```powershell
$env:SMOKE_ADMIN_EMAIL="admin@example.com"
$env:SMOKE_ADMIN_PASSWORD="admin-password"
$env:SMOKE_USER_EMAIL="smoke-vpn-user@example.com"
$env:SMOKE_USER_PASSWORD="password123"

.\scripts\smoke-vpn.ps1 -SkipXray
```

## Запуск на реальном узле с Xray

```powershell
$env:SMOKE_ADMIN_EMAIL="admin@example.com"
$env:SMOKE_ADMIN_PASSWORD="admin-password"
$env:SMOKE_USER_EMAIL="smoke-vpn-user@example.com"
$env:SMOKE_USER_PASSWORD="password123"

.\scripts\smoke-vpn.ps1 -BaseUrl "https://api.example.com/api/v1"
```

## Важное условие

Админский пользователь должен уже существовать и иметь роль `admin`.

Если админа ещё нет, временно создай пользователя через `/auth/register`, затем выдай роль в базе:

```sql
UPDATE users
SET role = 'admin'
WHERE email = 'admin@example.com';
```

## Ожидаемый результат

В конце скрипт должен вывести:

```text
Smoke test passed.
Subscription token: ...
Public subscription: ...
```

Если `-SkipXray` не указан, скрипт также проверит `POST /xray/deploy-reload`.

## Что проверять после smoke test

- Открой `/admin/`.
- Убедись, что тестовый пользователь виден в VPN entitlements.
- Проверь `active_devices`.
- Проверь Xray health/status.
- Открой public subscription URL на втором устройстве.
- Импортируй subscription/config в Xray/VLESS клиент.
