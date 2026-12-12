#Requires -RunAsAdministrator
<#
.SYNOPSIS
    Locally-managed Cloudflare Tunnel for FitPulse website (no Zero Trust plan needed).

.DESCRIPTION
    - Authenticates cloudflared (cert.pem), creates tunnel if missing
    - Reads tunnel UUID via 'tunnel list --output json' (create does NOT support json)
    - Writes config.yml and copies config + credentials + cert to the SERVICE profile:
      C:\Windows\System32\config\systemprofile\.cloudflared
    - Routes DNS for root and www, installs/repairs the Windows service, starts it
    - Publishes HTTP only. SSH stays on Tailscale.

.PARAMETER Domain
    Your Cloudflare zone, e.g. fittpulse.ru

.PARAMETER LocalPort
    Local HTTP port served by portproxy -> WSL NodePort. Default 30081.

.PARAMETER TunnelName
    Tunnel name. Default fitpulse-web.

.EXAMPLE
    .\cloudflare-tunnel-setup.ps1 -Domain fittpulse.ru

.NOTES
    ASCII-only file. If you add Cyrillic, save as UTF-8 WITH BOM (PowerShell 5.1).
#>
[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)][string]$Domain,
    [int]$LocalPort = 30081,
    [string]$TunnelName = 'fitpulse-web',
    [switch]$SkipWww
)

$ErrorActionPreference = 'Stop'

$BinDir     = 'C:\Cloudflared\bin'
$ExePath    = Join-Path $BinDir 'cloudflared.exe'
$UserDir    = Join-Path $env:USERPROFILE '.cloudflared'
$SvcDir     = 'C:\Windows\System32\config\systemprofile\.cloudflared'
$SvcConfig  = Join-Path $SvcDir 'config.yml'
$LogFile    = 'C:\Cloudflared\cloudflared.log'

function Write-Step {
    param(
        [string]$Message,
        [ValidateSet('Info', 'Ok', 'Warn', 'Err')][string]$Level = 'Info'
    )
    $color = switch ($Level) {
        'Ok'    { 'Green' }
        'Warn'  { 'Yellow' }
        'Err'   { 'Red' }
        default { 'Cyan' }
    }
    Write-Host $Message -ForegroundColor $color
}

function Invoke-Cf {
    param([string[]]$Arguments)
    $ErrorActionPreference = 'Continue'
    $out = & $ExePath @Arguments 2>&1
    if ($null -eq $out) { return '' }
    return (($out | ForEach-Object { $_.ToString() }) -join "`n").Trim()
}

# ---------------------------------------------------------------- 1 binary
Write-Step '=== [1/7] cloudflared binary ==='
New-Item -ItemType Directory -Force -Path $BinDir | Out-Null
New-Item -ItemType Directory -Force -Path $UserDir | Out-Null
New-Item -ItemType Directory -Force -Path $SvcDir | Out-Null

if (-not (Test-Path $ExePath)) {
    $cmd = Get-Command cloudflared -ErrorAction SilentlyContinue
    if (-not $cmd) {
        Write-Step 'cloudflared not found. Install: winget install --id Cloudflare.cloudflared' 'Err'
        exit 1
    }
    Copy-Item -LiteralPath $cmd.Source -Destination $ExePath -Force
    Write-Step "  copied binary to $ExePath" 'Ok'
}
Write-Step ("  version: " + (Invoke-Cf @('--version'))) 'Ok'

# ---------------------------------------------------------------- 2 login
Write-Step '=== [2/7] Authenticate (cert.pem) ==='
$certPath = Join-Path $UserDir 'cert.pem'
if (-not (Test-Path $certPath)) {
    Write-Step '  Browser will open - log in and SELECT YOUR ZONE.' 'Info'
    Invoke-Cf @('tunnel', 'login') | Out-Null
    if (-not (Test-Path $certPath)) {
        Write-Step 'cert.pem was not created - login failed or zone not selected.' 'Err'
        exit 1
    }
}
Copy-Item -LiteralPath $certPath -Destination (Join-Path $SvcDir 'cert.pem') -Force
Write-Step '  cert.pem ready (user + service profile)' 'Ok'

# ---------------------------------------------------------------- 3 tunnel
Write-Step '=== [3/7] Tunnel ==='
$listJson = Invoke-Cf @('tunnel', 'list', '--output', 'json')
$tunnelId = $null
try {
    $tunnels = $listJson | ConvertFrom-Json
    $found = $tunnels | Where-Object { $_.name -eq $TunnelName } | Select-Object -First 1
    if ($found) { $tunnelId = $found.id }
} catch { }

if (-not $tunnelId) {
    Write-Step "  creating tunnel '$TunnelName'..." 'Info'
    Invoke-Cf @('tunnel', 'create', $TunnelName) | Out-Null
    # 'create' does not support --output json; re-read the list instead
    $listJson = Invoke-Cf @('tunnel', 'list', '--output', 'json')
    $tunnels = $listJson | ConvertFrom-Json
    $found = $tunnels | Where-Object { $_.name -eq $TunnelName } | Select-Object -First 1
    if ($found) { $tunnelId = $found.id }
}

if (-not $tunnelId) {
    Write-Step 'Could not resolve tunnel UUID. Output of tunnel list:' 'Err'
    Write-Step $listJson 'Err'
    exit 1
}
Write-Step "  Tunnel ID: $tunnelId" 'Ok'

$credName = "$tunnelId.json"
$credUser = Join-Path $UserDir $credName
$credSvc  = Join-Path $SvcDir  $credName
if (-not (Test-Path $credUser)) {
    Write-Step "Credentials file missing: $credUser" 'Err'
    Write-Step 'Tunnel exists but was created on another machine. Delete and recreate:' 'Err'
    Write-Step "  $ExePath tunnel delete $TunnelName" 'Err'
    exit 1
}
Copy-Item -LiteralPath $credUser -Destination $credSvc -Force

# ---------------------------------------------------------------- 4 config
Write-Step '=== [4/7] config.yml ==='
$hostnames = @($Domain)
if (-not $SkipWww) { $hostnames += "www.$Domain" }

$lines = @(
    "tunnel: $tunnelId",
    "credentials-file: $credSvc",
    "logfile: $LogFile",
    '',
    'ingress:'
)
foreach ($h in $hostnames) {
    $lines += "  - hostname: $h"
    $lines += "    service: http://localhost:$LocalPort"
}
$lines += '  - service: http_status:404'

$content = ($lines -join "`r`n")
Set-Content -LiteralPath (Join-Path $UserDir 'config.yml') -Value $content -Encoding ASCII
Set-Content -LiteralPath $SvcConfig -Value $content -Encoding ASCII
Write-Step "  written: $SvcConfig" 'Ok'

$validate = Invoke-Cf @('tunnel', '--config', $SvcConfig, 'ingress', 'validate')
Write-Step "  $validate" 'Ok'

# ---------------------------------------------------------------- 5 dns
Write-Step '=== [5/7] DNS routes ==='
foreach ($h in $hostnames) {
    $res = Invoke-Cf @('tunnel', 'route', 'dns', '--overwrite-dns', $TunnelName, $h)
    Write-Step "  $h -> $tunnelId.cfargotunnel.com" 'Ok'
    if ($res -match 'error|failed') { Write-Step "    $res" 'Warn' }
}

# ---------------------------------------------------------------- 6 service
Write-Step '=== [6/7] Windows service ==='
$svc = Get-Service | Where-Object { $_.Name -match '^cloudflared$' } | Select-Object -First 1
if (-not $svc) {
    Invoke-Cf @('service', 'install') | Out-Null
    Start-Sleep -Seconds 2
    $svc = Get-Service | Where-Object { $_.Name -match '^cloudflared$' } | Select-Object -First 1
}
if (-not $svc) {
    Write-Step 'Service was not installed. Run manually: cloudflared.exe service install' 'Err'
    exit 1
}

$regPath  = "HKLM:\SYSTEM\CurrentControlSet\Services\$($svc.Name)"
$imagePath = '"{0}" --config="{1}" tunnel run' -f $ExePath, $SvcConfig
Set-ItemProperty -Path $regPath -Name ImagePath -Value $imagePath -Type ExpandString
Write-Step "  ImagePath = $imagePath" 'Ok'

Set-Service -Name $svc.Name -StartupType Automatic
if ($svc.Status -eq 'Running') { Restart-Service -Name $svc.Name -Force } else { Start-Service -Name $svc.Name }
Start-Sleep -Seconds 5
Write-Step ("  service state: " + (Get-Service -Name $svc.Name).Status) 'Ok'

# ---------------------------------------------------------------- 7 verify
Write-Step '=== [7/7] Verify ==='
Write-Step (Invoke-Cf @('tunnel', 'info', $TunnelName)) 'Info'

$origin = Test-NetConnection -ComputerName '127.0.0.1' -Port $LocalPort -InformationLevel Quiet -WarningAction SilentlyContinue
if ($origin) {
    Write-Step "  origin 127.0.0.1:$LocalPort is listening" 'Ok'
} else {
    Write-Step "  origin 127.0.0.1:$LocalPort is NOT listening - site will return 502 until app is deployed" 'Warn'
}

Write-Step '' 'Info'
Write-Step "Done. Set SSL/TLS mode to Full in Cloudflare dashboard." 'Ok'
Write-Step "Test:  curl -I https://$Domain" 'Info'
Write-Step "Logs:  $LogFile" 'Info'
Write-Step 'SSH for CI stays on Tailscale (100.106.13.46:2222) - unchanged.' 'Info'