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
docker cp "${Container}:$containerDump" $output
docker exec $Container rm -f $containerDump

Write-Host "Backup created: $output"
