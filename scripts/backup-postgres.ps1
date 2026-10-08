param(
    [string]$Container = "nebula-postgres-prod",
    [string]$Database = "nebula",
    [string]$User = "nebula",
    [string]$OutputDir = "backups"
)

$ErrorActionPreference = "Stop"

New-Item -ItemType Directory -Force -Path $OutputDir | Out-Null

$timestamp = Get-Date -Format "yyyyMMdd-HHmmss"
$output = Join-Path $OutputDir "$Database-$timestamp.dump"
$containerDump = "/tmp/$Database-$timestamp.dump"

Write-Host "Creating backup: $output"

docker exec $Container pg_dump -U $User -d $Database -Fc -f $containerDump
if ($LASTEXITCODE -ne 0) { throw "pg_dump failed." }
docker cp "${Container}:$containerDump" $output
if ($LASTEXITCODE -ne 0) { throw "Backup copy failed." }
if (-not (Test-Path -LiteralPath $output) -or (Get-Item -LiteralPath $output).Length -eq 0) { throw "Backup is empty." }
docker exec $Container rm -f $containerDump
if ($LASTEXITCODE -ne 0) { throw "Backup temporary file cleanup failed." }

Write-Host "Backup created: $output"
