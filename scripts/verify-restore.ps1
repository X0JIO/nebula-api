param(
    [Parameter(Mandatory=$true)][string]$BackupPath,
    [string]$Container='nebula-postgres-prod',
    [string]$User='nebula'
)
$ErrorActionPreference='Stop'
if (-not (Test-Path -LiteralPath $BackupPath)) { throw 'Backup not found.' }
$testDatabase='nebula_restore_' + [guid]::NewGuid().ToString('N')
$dump='/tmp/' + $testDatabase + '.dump'
$created=$false
try {
    docker exec $Container createdb -U $User $testDatabase
    if ($LASTEXITCODE -ne 0) { throw 'Cannot create restore test database.' }
    $created=$true
    docker cp $BackupPath "${Container}:$dump"
    if ($LASTEXITCODE -ne 0) { throw 'Cannot copy backup.' }
    docker exec $Container pg_restore -U $User -d $testDatabase --no-owner --exit-on-error --single-transaction $dump
    if ($LASTEXITCODE -ne 0) { throw 'Restore verification failed.' }
    $schema = docker exec $Container psql -U $User -d $testDatabase -At -v ON_ERROR_STOP=1 -c "SELECT count(*) FROM information_schema.tables WHERE table_schema='public' AND table_name IN ('users','vpn_entitlements','vpn_usage_totals','vpn_usage_daily','billing_subscriptions','billing_invoices','billing_webhook_events');"
    if ($LASTEXITCODE -ne 0 -or [int]$schema -ne 7) { throw 'Restored database is missing required tables.' }
    Write-Host 'Backup restored successfully into an isolated database.' -ForegroundColor Green
} finally {
    if ($created) {
        docker exec $Container dropdb -U $User $testDatabase
        if ($LASTEXITCODE -ne 0) { Write-Warning "Could not remove test database $testDatabase" }
    }
    docker exec $Container rm -f $dump
    if ($LASTEXITCODE -ne 0) { Write-Warning 'Could not remove temporary dump.' }
}
