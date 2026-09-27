param(
    [Parameter(Mandatory = $true)]
    [string]$BackupPath,
    [string]$Container = "nebula-postgres-prod",
    [string]$Database = "nebula",
    [string]$User = "nebula"
)

$ErrorActionPreference = "Stop"

if (-not (Test-Path $BackupPath)) {
    throw "Backup file not found: $BackupPath"
}

Write-Host "Restoring backup into $Database from $BackupPath"
Write-Host "This will clean existing objects in the target database."

$containerDump = "/tmp/nebula-restore.dump"

docker cp $BackupPath "${Container}:$containerDump"
docker exec $Container pg_restore -U $User -d $Database --clean --if-exists $containerDump
docker exec $Container rm -f $containerDump

Write-Host "Restore completed."
