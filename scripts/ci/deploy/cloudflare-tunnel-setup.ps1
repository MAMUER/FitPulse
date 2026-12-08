#Requires -Version 5.1
<#
.SYNOPSIS
  Set up Cloudflare Tunnel for FitPulse (SSH/API access without exposing ports publicly).

.DESCRIPTION
  Installs/checks cloudflared, creates a named tunnel, routes DNS hostname to the tunnel,
  and installs cloudflared as a Windows service. Requires Cloudflare account access.

  Prerequisites:
  - Domain added to Cloudflare and nameservers delegated at registrar.
  - Cloudflare Zero Trust account (free plan is enough).

.PARAMETER Domain
  Apex domain managed in Cloudflare (example: fittpulse.ru).

.PARAMETER TunnelName
  Tunnel name (default: fitpulse-vps).

.PARAMETER SshHostname
  Public hostname for SSH over tunnel (default: ssh.<Domain>).

.PARAMETER LocalSshPort
  Local SSH port to expose through tunnel (default: 2222).

.EXAMPLE
  powershell -ExecutionPolicy Bypass -File .\scripts\ci\deploy\cloudflare-tunnel-setup.ps1 -Domain fittpulse.ru
#>
[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)][string]$Domain,
    [string]$TunnelName = "fitpulse-vps",
    [string]$SshHostname = "",
    [int]$LocalSshPort = 2222
)

$ErrorActionPreference = 'Stop'

function Write-Step {
    param([string]$Message, [ValidateSet('Info','Ok','Warn','Err')]$Level = 'Info')
    $color = switch ($Level) { 'Ok' { 'Green' } 'Warn' { 'Yellow' } 'Err' { 'Red' } default { 'Cyan' } }
    Write-Host $Message -ForegroundColor $color
}

function Install-Cloudflared {
    $cmd = Get-Command cloudflared -ErrorAction SilentlyContinue
    if ($cmd) {
        Write-Step "cloudflared found: $($cmd.Source)" 'Ok'
        return $cmd.Source
    }
    $winget = Get-Command winget -ErrorAction SilentlyContinue
    if ($winget) {
        Write-Step "Installing cloudflared via winget..." 'Info'
        & winget install --id Cloudflare.cloudflared -e --accept-source-agreements --accept-package-agreements
        $cmd = Get-Command cloudflared -ErrorAction SilentlyContinue
        if ($cmd) { return $cmd.Source }
    }
    $destDir = Join-Path $env:ProgramFiles "cloudflared"
    New-Item -ItemType Directory -Path $destDir -Force | Out-Null
    $dest = Join-Path $destDir "cloudflared.exe"
    $url = "https://github.com/cloudflare/cloudflared/releases/latest/download/cloudflared-windows-amd64.exe"
    Write-Step "Downloading cloudflared..." 'Info'
    Invoke-WebRequest -Uri $url -OutFile $dest -UseBasicParsing
    $machinePath = [Environment]::GetEnvironmentVariable('Path', 'Machine')
    if ($machinePath -notlike "*$destDir*") {
        [Environment]::SetEnvironmentVariable('Path', "$machinePath;$destDir", 'Machine')
    }
    $env:Path = "$env:Path;$destDir"
    Write-Step "cloudflared installed: $dest" 'Ok'
    return $dest
}

if (-not $SshHostname) { $SshHostname = "ssh.$Domain" }

Write-Step "=== Cloudflare Tunnel setup ===" 'Info'
Write-Step "Domain: $Domain" 'Info'
Write-Step "Tunnel: $TunnelName" 'Info'
Write-Step "SSH hostname: $SshHostname -> localhost:$LocalSshPort" 'Info'

$ns = (& nslookup -type=ns $Domain 1.1.1.1 2>$null) -join "`n"
if ($ns -match "Non-existent domain|can't find") {
    Write-Step "WARNING: $Domain is not delegated to Cloudflare yet (public NS lookup fails)." 'Warn'
    Write-Step "Fix registrar nameservers first (Cloudflare Overview page shows required NS)." 'Warn'
}

$cloudflared = Install-Cloudflared
& $cloudflared --version

Write-Step "=== Login to Cloudflare (browser opens) ===" 'Info'
& $cloudflared tunnel login

Write-Step "=== Create tunnel (idempotent) ===" 'Info'
$existing = & $cloudflared tunnel list --output json 2>$null | ConvertFrom-Json
$match = $existing | Where-Object { $_.name -eq $TunnelName } | Select-Object -First 1
if ($match) {
    Write-Step "Tunnel already exists: $TunnelName ($($match.id))" 'Ok'
    $tunnelId = $match.id
} else {
    & $cloudflared tunnel create $TunnelName
    $existing = & $cloudflared tunnel list --output json 2>$null | ConvertFrom-Json
    $match = $existing | Where-Object { $_.name -eq $TunnelName } | Select-Object -First 1
    if (-not $match) { throw "Tunnel '$TunnelName' was not created" }
    $tunnelId = $match.id
    Write-Step "Tunnel created: $TunnelName ($tunnelId)" 'Ok'
}

Write-Step "=== Route DNS ===" 'Info'
Write-Step "Creating DNS route $SshHostname -> tunnel $TunnelName" 'Info'
& $cloudflared tunnel route dns $TunnelName $SshHostname

$configDir = Join-Path $env:ProgramData "cloudflared"
New-Item -ItemType Directory -Path $configDir -Force | Out-Null
$srcCred = Join-Path $env:USERPROFILE ".cloudflared\$tunnelId.json"
$credFile = Join-Path $configDir "$tunnelId.json"
if (Test-Path -LiteralPath $srcCred) {
    Copy-Item -LiteralPath $srcCred -Destination $credFile -Force
} elseif (-not (Test-Path -LiteralPath $credFile)) {
    throw "Tunnel credentials file not found: $srcCred"
}
$configFile = Join-Path $configDir "config.yml"
$config = @"
tunnel: $tunnelId
credentials-file: $credFile

ingress:
  - hostname: $SshHostname
    service: ssh://localhost:$LocalSshPort
  - service: http_status:404
"@
Set-Content -Path $configFile -Value $config -Encoding UTF8
Write-Step "Config written: $configFile" 'Ok'

Write-Step "=== Install/run service ===" 'Info'
& $cloudflared service uninstall 2>$null | Out-Null
& $cloudflared --config $configFile service install
Start-Service cloudflared -ErrorAction SilentlyContinue
& $cloudflared service start 2>$null | Out-Null

Write-Step "=== Done ===" 'Ok'
Write-Step "Add GitHub repo variable: CLOUDFLARE_TUNNEL_HOSTNAME=$SshHostname" 'Warn'
Write-Step "If domain is still Invalid nameservers, fix REG.RU delegation first." 'Warn'
