param(
    [string]$BaseUrl = "http://localhost:8080/api/v1",
    [string]$AdminEmail = $env:SMOKE_ADMIN_EMAIL,
    [SecureString]$AdminPassword = $env:SMOKE_ADMIN_PASSWORD,
    [string]$UserEmail = $env:SMOKE_USER_EMAIL,
    [SecureString]$UserPassword = $env:SMOKE_USER_PASSWORD,
    [int]$MaxDevices = 2,
    [switch]$SkipXray,
    [string]$SocksProxy = "",
    [string]$ExpectedExitIP = "",
    [string]$PaymentID = ""
)

$ErrorActionPreference = "Stop"

if (-not $AdminEmail -or -not $AdminPassword) {
    throw "Set -AdminEmail/-AdminPassword or SMOKE_ADMIN_EMAIL/SMOKE_ADMIN_PASSWORD."
}

if (-not $UserEmail) {
    $UserEmail = "smoke-$([guid]::NewGuid().ToString('N'))@example.com"
}

if (-not $UserPassword) {
    $UserPassword = ConvertTo-SecureString ([guid]::NewGuid().ToString('N')) -AsPlainText -Force
}

if ($MaxDevices -ne 2) { throw "This scenario requires MaxDevices=2." }

function Read-Secret([SecureString]$Secret) {
    $ptr = [Runtime.InteropServices.Marshal]::SecureStringToBSTR($Secret)
    try { return [Runtime.InteropServices.Marshal]::PtrToStringBSTR($ptr) }
    finally { [Runtime.InteropServices.Marshal]::ZeroFreeBSTR($ptr) }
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
        TimeoutSec = 30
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
            password = (Read-Secret $Password)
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
            password = (Read-Secret $UserPassword)
        } | Out-Null
    Write-Host "   Registered $UserEmail"
    } catch {
    if ($null -eq $_.Exception.Response -or [int]$_.Exception.Response.StatusCode -ne 409) { throw }
    Write-Host "   Existing test user."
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

function Read-Subscription {
    return (Invoke-WebRequest -Uri "$BaseUrl/vpn/subscription" -Headers @{Authorization="Bearer $userToken"} -UseBasicParsing -TimeoutSec 30).Content
}

Write-Host "12. Revoke device and verify subscription..."
Invoke-Json -Method POST -Path "/vpn/devices/$($device1.device_id)/revoke" -Token $userToken | Out-Null
$afterRevoke = Read-Subscription
$active = @(Invoke-Json -Method GET -Path /vpn/devices -Token $userToken)
if (-not ($active | Where-Object { $_.id -eq $device1.device_id -and $_.revoked })) { throw "Device was not revoked." }
if (@($afterRevoke -split "`n" | Where-Object { $_ -match '^vless://' }).Count -ne 1) { throw "Revoked config still appears in subscription." }

Write-Host "13. Delete device..."
Invoke-Json -Method DELETE -Path "/vpn/devices/$($device1.device_id)" -Token $userToken | Out-Null
$devices = @(Invoke-Json -Method GET -Path /vpn/devices -Token $userToken)
if ($devices | Where-Object { $_.id -eq $device1.device_id }) { throw "Deleted device still exists." }

if ($SocksProxy) {
    Write-Host "14. Internet through VPN and usage collection..."
    Write-Host "Import the SECOND device config into the client used by SocksProxy:"
    Write-Host $device2.config
    Read-Host "Connect the client, then press Enter" | Out-Null
    $before = Invoke-Json -Method GET -Path "/admin/users/$($user.id)/vpn-connection" -Token $adminToken
    $exitIP = & curl.exe --fail --silent --show-error --max-time 30 --proxy $SocksProxy https://api.ipify.org
    if ($LASTEXITCODE -ne 0) { throw "VPN HTTPS/DNS request failed." }
    if ($ExpectedExitIP -and $exitIP.Trim() -ne $ExpectedExitIP) { throw "Unexpected VPN exit IP." }
    & curl.exe --fail --silent --show-error --max-time 60 --proxy $SocksProxy --output NUL 'https://speed.cloudflare.com/__down?bytes=1048576'
    if ($LASTEXITCODE -ne 0) { throw "VPN download failed." }
    $deadline = (Get-Date).AddSeconds(120)
    do {
        Start-Sleep -Seconds 3
        $after = Invoke-Json -Method GET -Path "/admin/users/$($user.id)/vpn-connection" -Token $adminToken
    } while ([long]$after.stats.traffic -le [long]$before.stats.traffic -and (Get-Date) -lt $deadline)
    if ($after.stats.error -or [long]$after.stats.traffic -le [long]$before.stats.traffic) { throw "VPN usage did not increase." }
} else { Write-Host "14. External device/internet/traffic: NOT TESTED (provide -SocksProxy)." -ForegroundColor Yellow }

Write-Host "15. Pause, resume and expiry..."
Invoke-Json -Method POST -Path "/admin/users/$($user.id)/vpn-access/pause" -Token $adminToken | Out-Null
Invoke-ExpectFailure -Method POST -Path /vpn/provision -Token $userToken -ExpectedStatus 403 -Body @{protocol='vless';name='blocked';platform='windows'}
Invoke-Json -Method POST -Path "/admin/users/$($user.id)/vpn-access/resume" -Token $adminToken | Out-Null
Invoke-Json -Method PUT -Path "/admin/users/$($user.id)/vpn-access" -Token $adminToken -Body @{plan='pro';status='active';max_devices=2;expires_at=(Get-Date).ToUniversalTime().AddMinutes(-1).ToString('o')} | Out-Null
Invoke-ExpectFailure -Method POST -Path /vpn/provision -Token $userToken -ExpectedStatus 403 -Body @{protocol='vless';name='expired';platform='windows'}
Invoke-Json -Method POST -Path "/admin/users/$($user.id)/vpn-access/cancel" -Token $adminToken | Out-Null
Invoke-ExpectFailure -Method POST -Path /vpn/provision -Token $userToken -ExpectedStatus 403 -Body @{protocol='vless';name='cancelled';platform='windows'}

if ($PaymentID) {
    Write-Host "16. YooKassa provider verification and duplicate webhook..."
    $payment = Invoke-Json -Method GET -Path "/admin/billing/payments/$PaymentID/verify" -Token $adminToken
    if (-not $payment.paid -or $payment.status -ne 'succeeded') { throw "Payment is not confirmed by provider." }
    $payload = @{type='notification';event='payment.succeeded';object=@{id=$PaymentID}}
    Invoke-Json -Method POST -Path /billing/webhooks/yookassa -Body $payload | Out-Null
    $paidUser = $payment.metadata.user_id
    if (-not $paidUser) { throw "Payment has no user_id metadata." }
    $first = Invoke-Json -Method GET -Path "/admin/users/$paidUser/vpn-connection" -Token $adminToken
    Invoke-Json -Method POST -Path /billing/webhooks/yookassa -Body $payload | Out-Null
    $second = Invoke-Json -Method GET -Path "/admin/users/$paidUser/vpn-connection" -Token $adminToken
    if ($second.entitlement.status -ne 'active' -or $first.entitlement.expires_at -ne $second.entitlement.expires_at) { throw "Payment activation/idempotency failed." }
} else { Write-Host "16. YooKassa real payment: NOT TESTED (provide -PaymentID from test shop)." -ForegroundColor Yellow }

Write-Host "API lifecycle checks passed. Optional checks marked NOT TESTED require a separate run." -ForegroundColor Green
