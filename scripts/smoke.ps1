param(
    [string]$BaseUrl = "http://127.0.0.1:8080",
    [string]$AdminToken = $env:ADMIN_JWT_TOKEN
)

$ErrorActionPreference = "Stop"

function Assert-Status {
    param([string]$Name, [string]$Uri, [hashtable]$Headers = @{})

    try {
        $response = Invoke-WebRequest -UseBasicParsing -Uri $Uri -Headers $Headers -TimeoutSec 10
    } catch {
		$message = if ($_.Exception -and $_.Exception.Message) { $_.Exception.Message } else { ($_ | Out-String).Trim() }
		throw "$Name failed: $message"
    }

    if ($response.StatusCode -ne 200) {
        throw "$Name returned HTTP $($response.StatusCode)"
    }

    Write-Host "[OK] $Name"
}

Assert-Status -Name "API health" -Uri "$BaseUrl/api/v1/health"
Assert-Status -Name "Admin UI" -Uri "$BaseUrl/admin/"
Assert-Status -Name "Prometheus metrics" -Uri "$BaseUrl/metrics"

if ($AdminToken) {
    Assert-Status -Name "Admin operations" -Uri "$BaseUrl/api/v1/admin/operations" -Headers @{
        Authorization = "Bearer $AdminToken"
    }
} else {
    Write-Host "[SKIP] Admin operations (set ADMIN_JWT_TOKEN to enable)"
}

Write-Host "Smoke tests passed."
