param(
    [switch]$InstallOnly
)

$ErrorActionPreference = "Stop"
$projectRoot = Split-Path -Parent $PSScriptRoot
$adminDir = Join-Path $projectRoot "web\admin"
$bundledPnpm = Join-Path $env:USERPROFILE ".cache\codex-runtimes\codex-primary-runtime\dependencies\bin\fallback\pnpm.cmd"
$bundledNodeDir = Join-Path $env:USERPROFILE ".cache\codex-runtimes\codex-primary-runtime\dependencies\node\bin"
$bundledNode = Join-Path $bundledNodeDir "node.exe"

# pnpm can be available through Codex while node.exe is absent from the user's PATH.
# Package scripts invoke `node` directly, so expose the matching bundled runtime.
if (-not (Get-Command node.exe -ErrorAction SilentlyContinue) -and (Test-Path -LiteralPath $bundledNode)) {
    $env:PATH = "$bundledNodeDir;$env:PATH"
}

function Invoke-Checked {
    param([string]$Executable, [string[]]$Arguments)

    & $Executable @Arguments
    if ($LASTEXITCODE -ne 0) {
        throw "Frontend command failed with exit code $LASTEXITCODE"
    }
}

$pnpm = Get-Command pnpm.cmd -ErrorAction SilentlyContinue
if (-not $pnpm) {
    $pnpm = Get-Command pnpm -ErrorAction SilentlyContinue
}

if ($pnpm) {
    $runner = $pnpm.Source
    Invoke-Checked $runner @("--dir", $adminDir, "install", "--frozen-lockfile")
    if (-not $InstallOnly) {
        Invoke-Checked $runner @("--dir", $adminDir, "run", "build")
    }
    exit 0
}

if (Test-Path -LiteralPath $bundledPnpm) {
    Invoke-Checked $bundledPnpm @("--dir", $adminDir, "install", "--frozen-lockfile")
    if (-not $InstallOnly) {
        Invoke-Checked $bundledPnpm @("--dir", $adminDir, "run", "build")
    }
    exit 0
}

$npm = Get-Command npm.cmd -ErrorAction SilentlyContinue
if (-not $npm) {
    $npm = Get-Command npm -ErrorAction SilentlyContinue
}

if ($npm) {
    Invoke-Checked $npm.Source @("--prefix", $adminDir, "install")
    if (-not $InstallOnly) {
        Invoke-Checked $npm.Source @("--prefix", $adminDir, "run", "build")
    }
    exit 0
}

throw "Node package manager not found. Install Node.js or pnpm, then run make admin-build again."
