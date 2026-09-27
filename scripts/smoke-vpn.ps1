param(
    [string]$BaseUrl = "http://localhost:8080/api/v1",
    [string]$AdminEmail = $env:SMOKE_ADMIN_EMAIL,
    [SecureString]$AdminPassword = $env:SMOKE_ADMIN_PASSWORD,
    [string]$UserEmail = $env:SMOKE_USER_EMAIL,
    [SecureString]$UserPassword = $env:SMOKE_USER_PASSWORD,
    [int]$MaxDevices = 2,
    [switch]$SkipXray
)

$ErrorActionPreference = "Stop"

if (-not $AdminEmail -or -not $AdminPassword) {
    throw "Set -AdminEmail/-AdminPassword or SMOKE_ADMIN_EMAIL/SMOKE_ADMIN_PASSWORD."
}

if (-not $UserEmail) {
    $UserEmail = "smoke-vpn-user@example.com"
}

if (-not $UserPassword) {
    $UserPassword = "password123"
}

function Invoke-Json {
    param(
        [string]$Method,
        [string]$Path,
        [object]$Body = $null,
        [string]$Token = "",
        [hashtable]$Headers = @{}
    )

    $requestHeaders = @{}
    foreach ($key in $Headers.Keys) {
        $requestHeaders[$key] = $Headers[$key]
    }

    if ($Token) {
        $requestHeaders["Authorization"] = "Bearer $Token"
    }

    $params = @{
        Method = $Method
        Uri = "$BaseUrl$Path"
        Headers = $requestHeaders
        UseBasicParsing = $true
    }

    if ($null -ne $Body) {
        $params["ContentType"] = "application/json"
        $params["Body"] = ($Body | ConvertTo-Json -Depth 10)
    }

    $response = Invoke-WebRequest @params

    if (-not $response.Content) {
        return $null
    }

    return $response.Content | ConvertFrom-Json
}

function Invoke-ExpectFailure {
    param(
        [string]$Method,
        [string]$Path,
        [object]$Body,
        [string]$Token,
        [int]$ExpectedStatus
    )

    try {
        Invoke-Json -Method $Method -Path $Path -Body $Body -Token $Token | Out-Null
    } catch {
        $response = $_.Exception.Response
        if ($null -eq $response) {
            throw
        }

        $status = [int]$response.StatusCode
        if ($status -ne $ExpectedStatus) {
            throw "Expected HTTP $ExpectedStatus, got HTTP $status."
        }

        return
    }

    throw "Expected request to fail with HTTP $ExpectedStatus, but it succeeded."
}

function Login {
    param(
        [string]$Email,
        [SecureString]$Password,
        [string]$DeviceName
    )

    return Invoke-Json `
        -Method "POST" `
        -Path "/auth/login" `
        -Headers @{
            "X-Device-Fingerprint" = "smoke-$([guid]::NewGuid())"
            "X-Device-Name" = $DeviceName
        } `
        -Body @{
            email = $Email
            password = $Password
        }
}

Write-Host "== Nebula VPN smoke test ==" -ForegroundColor Cyan
Write-Host "API: $BaseUrl"

Write-Host "1. Health..."
$health = Invoke-Json -Method "GET" -Path "/health"
if ($health.status -ne "ok") {
    throw "Health check failed."
}

Write-Host "2. Admin login..."
$adminTokens = Login -Email $AdminEmail -Password $AdminPassword -DeviceName "Smoke admin"
$adminToken = $adminTokens.access_token

Write-Host "3. Ensure test user exists..."
try {
    Invoke-Json `
        -Method "POST" `
        -Path "/auth/register" `
        -Body @{
            email = $UserEmail
            password = $UserPassword
        } | Out-Null
    Write-Host "   Registered $UserEmail"
} catch {
    Write-Host "   Register skipped: user may already exist."
}

Write-Host "4. User login..."
$userTokens = Login -Email $UserEmail -Password $UserPassword -DeviceName "Smoke user"
$userToken = $userTokens.access_token
$user = Invoke-Json -Method "GET" -Path "/users/me" -Token $userToken
Write-Host "   User ID: $($user.id)"

Write-Host "5. Grant VPN access..."
$expiresAt = (Get-Date).ToUniversalTime().AddDays(7).ToString("o")
$grant = Invoke-Json `
    -Method "PUT" `
    -Path "/admin/users/$($user.id)/vpn-access" `
    -Token $adminToken `
    -Body @{
        plan = "pro"
        status = "active"
        max_devices = $MaxDevices
        expires_at = $expiresAt
    }
Write-Host "   Entitlement: $($grant.status), max_devices=$($grant.max_devices)"

if (-not $SkipXray) {
    Write-Host "6. Xray deploy + reload..."
    Invoke-Json -Method "POST" -Path "/xray/deploy-reload" -Token $adminToken | Out-Null
} else {
    Write-Host "6. Xray deploy + reload skipped."
}

Write-Host "7. Provision device 1..."
$device1 = Invoke-Json `
    -Method "POST" `
    -Path "/vpn/provision" `
    -Token $userToken `
    -Body @{
        protocol = "vless"
        name = "Smoke laptop"
        platform = "windows"
    }
Write-Host "   Device 1: $($device1.device_id)"

Write-Host "8. Provision device 2..."
$device2 = Invoke-Json `
    -Method "POST" `
    -Path "/vpn/provision" `
    -Token $userToken `
    -Body @{
        protocol = "vless"
        name = "Smoke phone"
        platform = "ios"
    }
Write-Host "   Device 2: $($device2.device_id)"

Write-Host "9. Verify third device is blocked..."
Invoke-ExpectFailure `
    -Method "POST" `
    -Path "/vpn/provision" `
    -Token $userToken `
    -ExpectedStatus 403 `
    -Body @{
        protocol = "vless"
        name = "Smoke extra"
        platform = "android"
    }
Write-Host "   Third device blocked as expected."

Write-Host "10. Subscription..."
$subscription = Invoke-WebRequest `
    -Method "GET" `
    -Uri "$BaseUrl/vpn/subscription" `
    -Headers @{ Authorization = "Bearer $userToken" } `
    -UseBasicParsing

if (-not $subscription.Content.Contains("vless://")) {
    throw "Subscription does not contain vless config."
}
Write-Host "   Subscription contains VLESS config."

Write-Host "11. Admin dashboard..."
$dashboard = Invoke-Json -Method "GET" -Path "/admin/vpn/dashboard" -Token $adminToken
Write-Host "   Active=$($dashboard.active), devices=$($dashboard.active_devices), traffic=$($dashboard.traffic)"

Write-Host ""
Write-Host "Smoke test passed." -ForegroundColor Green
Write-Host "Subscription token: $($device1.subscription_token)"
Write-Host "Public subscription: $BaseUrl/subscription/$($device1.subscription_token)"
