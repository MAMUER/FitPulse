#Requires -RunAsAdministrator
<#
.SYNOPSIS
  Настройка Cloudflare Tunnel для SSH к WSL (публичный доступ без Amnezia и без проброса портов).

.DESCRIPTION
  Поднимает cloudflared с постоянным туннелем, который публикует локальный SSH (127.0.0.1:2222)
  как hostname ssh.<ваш-домен>. После этого GitHub-раннер подключается по SSH к этому hostname
  независимо от Tailscale/Amnezia.

.PARAMETER Domain
  Ваш домен в Cloudflare, например fittpulse.ru.

.PARAMETER TunnelHostname
  Публичный SSH-хост. По умолчанию ssh.<Domain>.

.PARAMETER LocalPort
  Локальный порт SSH (portproxy Windows -> WSL). По умолчанию 2222.

.EXAMPLE
  .\cloudflare-tunnel-setup.ps1 -Domain fittpulse.ru
#>
[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)][string]$Domain,
    [string]$TunnelHostname = "ssh.$Domain",
    [int]$LocalPort = 2222
)

$ErrorActionPreference = 'Stop'

function Write-Step { param([string]$Message,[ValidateSet('Info','Ok','Warn','Err','Cyan')]$Level='Info')
  $c = switch ($Level) { 'Ok'{ 'Green' } 'Warn'{ 'Yellow' } 'Err'{ 'Red' } default { 'Cyan' } }
  Write-Host $Message -ForegroundColor $c
}

if (-not (Get-Command cloudflared -ErrorAction SilentlyContinue)) {
    Write-Step '❌ cloudflared не установлен. Установите: winget install --id Cloudflare.cloudflared' 'Err'
    exit 1
}

Write-Step "=== Настройка Cloudflare Tunnel для ${TunnelHostname} ==="

# 1. Логин (откроет браузер для выбора домена в Cloudflare).
Write-Step '-> cloudflared tunnel login' 'Info'
cloudflared tunnel login

# 2. Создаём постоянный туннель (если ещё нет).
$tunnelName = "fitpulse-ssh"
$tunnelsJson = (cloudflared tunnel list --output json | ConvertFrom-Json)
$tunnel = $tunnelsJson | Where-Object { $_.name -eq $tunnelName } | Select-Object -First 1
if (-not $tunnel) {
    Write-Step "-> Создание туннеля ${tunnelName}..." 'Info'
    $created = (cloudflared tunnel create $tunnelName --output json | ConvertFrom-Json)
    $tunnelId = $created.id
} else {
    $tunnelId = $tunnel.id
}
Write-Step "✅ Tunnel ID: $tunnelId" 'Ok'

# 3. DNS-запись ssh.<domain> -> туннель.
Write-Step "-> Привязка ${TunnelHostname} к туннелю..." 'Info'
cloudflared tunnel route dns $tunnelName $TunnelHostname

# 4. Конфиг туннеля.
$configDir = "$env:USERPROFILE\.cloudflared"
New-Item -ItemType Directory -Force -Path $configDir | Out-Null
$configPath = Join-Path $configDir "config.yml"
@"
tunnel: $tunnelId
credentials-file: $(Join-Path $configDir "$tunnelId.json")

ingress:
  - hostname: $TunnelHostname
    service: tcp://127.0.0.1:$LocalPort
  - service: http_status:404
"@ | Set-Content -LiteralPath $configPath -Encoding UTF8
Write-Step "✅ Конфиг: $configPath" 'Ok'

# 5. Установка как службы Windows (автозапуск).
Write-Step '-> Установка cloudflared как службы...' 'Info'
cloudflared service install $configPath
Set-Service -Name 'cloudflared' -StartupType Automatic -ErrorAction SilentlyContinue
Start-Service -Name 'cloudflared' -ErrorAction SilentlyContinue

Write-Step "✅ Готово. Публичный SSH: ${TunnelHostname}:${LocalPort}" 'Ok'
Write-Step "   В GitHub задайте: VPS_HOST=${TunnelHostname}, VPS_PORT=${LocalPort}" 'Cyan'
Write-Step '   Раннер должен уметь cloudflared access tcp (см. правку workflow).' 'Cyan'