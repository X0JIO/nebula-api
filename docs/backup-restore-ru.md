# Backup и restore Postgres

Перед production-релизом нужен регулярный backup БД и проверенный restore.

## Backup для Docker Compose production

```powershell
.\scripts\backup-postgres.ps1
```

По умолчанию скрипт использует:

- container: `nebula-postgres-prod`
- database: `nebula`
- user: `nebula`
- output dir: `backups`

С явными параметрами:

```powershell
.\scripts\backup-postgres.ps1 `
  -Container "nebula-postgres-prod" `
  -Database "nebula" `
  -User "nebula" `
  -OutputDir "D:\nebula-backups"
```

## Restore

```powershell
.\scripts\restore-postgres.ps1 -BackupPath ".\backups\nebula-20260912-120000.dump"
```

Restore использует `pg_restore --clean --if-exists`, поэтому существующие объекты в целевой БД будут заменены.

## Рекомендации

- Храни backup вне сервера, где работает Postgres.
- Минимум один раз проверь restore на отдельной тестовой БД.
- Автоматизируй ежедневный backup через Task Scheduler, cron или CI/CD runner.
- Перед миграциями делай ручной backup.
