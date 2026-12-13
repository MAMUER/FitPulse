#Requires -RunAsAdministrator
<#
.SYNOPSIS
    Restore WSL2 networking for FitPulse CI/CD: portproxy, firewall, MTU, Tailscale.

.DESCRIPTION
    - Detects the real eth0 IP of the distro (ignores k3s cni0/flannel and DNS-tunnel addresses)
    - Removes ALL stale portproxy rules for the managed ports on ANY listen address
    - Recreates them with correct listen -> connect port mapping (2222 -> 22 by default)
    - Verifies that the backend port is actually open inside WSL
    - Opens the firewall for the tailnet only (100.64.0.0/10)

.PARAMETER Distro
    WSL distro name. Empty = auto-detect (prefers Ubuntu, skips docker-desktop).

.PARAMETER PortMap
    listen port = connect port. Default: 2222->22, 6443->6443, 30300->30300, 30081->30081.

.PARAMETER Restart
    Do a full 'wsl --shutdown' first (slow, kills running processes).

.PARAMETER RegisterTask
    Register a scheduled task that runs this script at logon (+30s delay).

.EXAMPLE
    .\Fix-Wsl-Portproxy.ps1 -Distro Ubuntu-26.04 -RegisterTask

.NOTES
    ASCII-only file. If you add Cyrillic, save as UTF-8 WITH BOM (PowerShell 5.1).
#>
[CmdletBinding()]
param(
    [string]$Distro = '',
    [hashtable]$PortMap = @{ '2222' = 22; '6443' = 6443; '30300' = 30300; '30081' = 30081 },
    [int]$Mtu = 1350,
    [int]$TimeoutSec = 180,
    [switch]$Restart,
    [switch]$RegisterTask
)

$ErrorActionPreference = 'Stop'
$env:WSL_UTF8 = '1'

function Write-Step {
    param(
        [string]$Message,
        [ValidateSet('Info', 'Ok', 'Warn', 'Err')]
        [string]$Level = 'Info'
    )
    $color = switch ($Level) {
        'Ok'    { 'Green' }
        'Warn'  { 'Yellow' }
        'Err'   { 'Red' }
        default { 'Cyan' }
    }
    Write-Host $Message -ForegroundColor $color
}

function Invoke-Wsl {
    param(
        [Parameter(Mandatory = $true)][string]$Command,
        [switch]$AsRoot
    )
    $ErrorActionPreference = 'Continue'

    $wslArgs = @()
    if ($Distro) { $wslArgs += @('-d', $Distro) }
    if ($AsRoot) { $wslArgs += @('-u', 'root') }
    $wslArgs += @('-e', 'sh', '-c', $Command)

    $out = & wsl.exe @wslArgs 2>&1
    if ($null -eq $out) { return '' }
    return (($out | ForEach-Object { $_.ToString() }) -join "`n").Trim()
}

function Wait-WslIp {
    param([int]$TimeoutSec = 180)

    $deadline = (Get-Date).AddSeconds($TimeoutSec)
    Invoke-Wsl -Command 'true' | Out-Null

    while ((Get-Date) -lt $deadline) {
        # eth0 ONLY: k3s creates cni0/flannel with 10.42.x.x, DNS tunnel uses 10.255.255.254
        $raw = Invoke-Wsl -Command 'ip -o -4 addr show dev eth0 scope global 2>/dev/null'
        if ($raw) {
            $m = [regex]::Match($raw, 'inet\s+(\d{1,3}(?:\.\d{1,3}){3})')
            if ($m.Success) { return $m.Groups[1].Value }
        }
        Start-Sleep -Seconds 2
    }
    return $null
}

function Clear-StalePortProxy {
    param([int[]]$ListenPorts)

    $ErrorActionPreference = 'Continue'
    $lines = & netsh.exe interface portproxy show v4tov4 2>&1 | ForEach-Object { "$_" }
    foreach ($line in $lines) {
        $f = @($line -split '\s+' | Where-Object { $_ })
        if ($f.Count -ge 4 -and $f[1] -match '^\d+$' -and $f[3] -match '^\d+$') {
            $lp = [int]$f[1]
            if ($ListenPorts -contains $lp) {
                & netsh.exe interface portproxy delete v4tov4 listenport=$lp listenaddress=$f[0] 2>&1 | Out-Null
                Write-Step "  removed stale: $($f[0]):$lp -> $($f[2]):$($f[3])" 'Warn'
            }
        }
    }
}

function Set-TailnetFirewallRule {
    param([int]$Port, [string]$Description)

    $name = "Allow WSL port $Port (Tailscale only)"
    Get-NetFirewallRule -DisplayName $name -ErrorAction SilentlyContinue |
        Remove-NetFirewallRule -ErrorAction SilentlyContinue

    New-NetFirewallRule -DisplayName $name -Direction Inbound -LocalPort $Port -Protocol TCP `
        -Action Allow -RemoteAddress @('100.64.0.0/10') -Profile Any -Description $Description | Out-Null

    Write-Step "  firewall: $name" 'Ok'
}

# ---------------------------------------------------------------- 0
if (-not $Distro) {
    $list = @(& wsl.exe -l -q 2>$null | ForEach-Object { "$_".Trim() } |
        Where-Object { $_ -and $_ -notmatch 'docker-desktop' })
    $pick = $list | Where-Object { $_ -match 'Ubuntu' } | Select-Object -First 1
    if (-not $pick) { $pick = $list | Select-Object -First 1 }
    if (-not $pick) {
        Write-Step 'No usable WSL distro found. Install Ubuntu first.' 'Err'
        exit 1
    }
    $Distro = $pick
    Write-Step "Distro: $Distro (auto)" 'Ok'
} else {
    Write-Step "Distro: $Distro" 'Ok'
}

# ---------------------------------------------------------------- 1
if ($Restart) {
    Write-Step '=== [1/6] Restart WSL ==='
    $ErrorActionPreference = 'Continue'
    & wsl.exe --shutdown 2>&1 | Out-Null
    $ErrorActionPreference = 'Stop'
    Start-Sleep -Seconds 3
} else {
    Write-Step '=== [1/6] Wake WSL (no shutdown) ==='
    Invoke-Wsl -Command 'true' | Out-Null
}

# ---------------------------------------------------------------- 2
Write-Step '=== [2/6] WSL IP (eth0) ==='
$wslIp = Wait-WslIp -TimeoutSec $TimeoutSec
if ([string]::IsNullOrWhiteSpace($wslIp)) {
    Write-Step 'No eth0 IPv4 found. Diagnostics:' 'Err'
    Write-Step ("  ip addr : '" + (Invoke-Wsl -Command 'ip -4 addr 2>/dev/null') + "'") 'Err'
    Write-Step '  Check: wsl -l -v   /   wsl --set-default Ubuntu-26.04' 'Err'
    exit 1
}
Write-Step "WSL IP: $wslIp" 'Ok'

# ---------------------------------------------------------------- 3
Write-Step '=== [3/6] WSL services (ssh, k3s) ==='
$init = Invoke-Wsl -AsRoot -Command 'ps -p 1 -o comm= 2>/dev/null'
if ($init -notmatch 'systemd') {
    Write-Step 'systemd is not PID 1 - systemctl will not work.' 'Warn'
    Write-Step '  Add to /etc/wsl.conf:  [boot]  systemd=true   then: wsl --shutdown' 'Warn'
}

$svcCmd = 'for s in ssh.socket ssh.service k3s; do systemctl is-enabled "$s" >/dev/null 2>&1 || systemctl enable "$s" >/dev/null 2>&1; systemctl is-active "$s" >/dev/null 2>&1 || systemctl start "$s" >/dev/null 2>&1; done; systemctl is-active ssh.socket k3s 2>/dev/null; true'
$svcState = Invoke-Wsl -AsRoot -Command $svcCmd
Write-Step ("  ssh.socket/k3s: " + ($svcState -replace '\s+', ' ')) 'Ok'

# ---------------------------------------------------------------- 4
Write-Step '=== [4/6] Portproxy (cleanup + rebuild + verify) ==='
$iph = Get-Service -Name iphlpsvc -ErrorAction SilentlyContinue
if ($iph -and $iph.Status -ne 'Running') {
    Set-Service -Name iphlpsvc -StartupType Automatic
    Start-Service -Name iphlpsvc
    Write-Step '  IP Helper (iphlpsvc) started' 'Ok'
}

$listenPorts = @($PortMap.Keys | ForEach-Object { [int]$_ } | Sort-Object)
Clear-StalePortProxy -ListenPorts $listenPorts

foreach ($lp in $listenPorts) {
    $cp = [int]$PortMap["$lp"]

    & netsh.exe interface portproxy add v4tov4 listenport=$lp listenaddress=0.0.0.0 connectport=$cp connectaddress=$wslIp 2>&1 | Out-Null
    Write-Step "  0.0.0.0:$lp -> ${wslIp}:$cp" 'Ok'

    $open = Test-NetConnection -ComputerName $wslIp -Port $cp -InformationLevel Quiet -WarningAction SilentlyContinue
    if ($open) {
        Write-Step "    backend ${wslIp}:$cp reachable" 'Ok'
    } else {
        Write-Step "    backend ${wslIp}:$cp NOT listening - service inside WSL is down" 'Warn'
    }
}

# ---------------------------------------------------------------- 5
Write-Step '=== [5/6] Firewall (tailnet + Tailscale UDP) ==='

# 1. Правила для проброса портов (TCP)
foreach ($lp in $listenPorts) {
    Set-TailnetFirewallRule -Port $lp -Description "FitPulse CI/CD: WSL port $lp from Tailscale only"
}

# 2. Критически важно для Tailscale: открываем UDP 41641 для прямого P2P соединения (hole-punching)
# Без этого правила Tailscale будет вынужден использовать медленные DERP-ретрансляторы вместо прямого соединения с VPS
$tsRuleName = "Allow Tailscale UDP 41641 (P2P)"
Get-NetFirewallRule -DisplayName $tsRuleName -ErrorAction SilentlyContinue | Remove-NetFirewallRule -ErrorAction SilentlyContinue
New-NetFirewallRule -DisplayName $tsRuleName -Direction Inbound -LocalPort 41641 -Protocol UDP `
    -Action Allow -RemoteAddress Any -Profile Any -Description "Allow Tailscale UDP traffic for direct P2P hole-punching" | Out-Null
Write-Step "  firewall: $tsRuleName (UDP)" 'Ok'

# ---------------------------------------------------------------- 6
Write-Step '=== [6/6] MTU + Tailscale ==='
Invoke-Wsl -AsRoot -Command "ip link set dev eth0 mtu $Mtu 2>/dev/null; true" | Out-Null
Write-Step "  eth0 MTU = $Mtu" 'Ok'

$ts = Get-Service -Name 'Tailscale' -ErrorAction SilentlyContinue
if (-not $ts) {
    Write-Step 'Tailscale service not found - install Tailscale first' 'Err'
    exit 1
}
if ($ts.Status -ne 'Running') {
    Start-Service -Name 'Tailscale'
    Start-Sleep -Seconds 5
}
$ErrorActionPreference = 'Continue'
$tsIp = (& tailscale.exe ip -4 2>$null) -join ' '
$ErrorActionPreference = 'Stop'
if ($tsIp) {
    Write-Step "  Tailscale IP: $tsIp" 'Ok'
    Write-Step "  Test from Windows : ssh -p 2222 mihni@127.0.0.1" 'Info'
    Write-Step "  Test from tailnet : ssh -p 2222 mihni@$tsIp" 'Info'
} else {
    Write-Step '  tailscale ip -4 returned nothing (not logged in?)' 'Warn'
}

Write-Step '  WSL listeners:' 'Info'
Write-Step (Invoke-Wsl -Command 'ss -tln 2>/dev/null') 'Info'

# ---------------------------------------------------------------- task
if ($RegisterTask) {
    $scriptPath = $PSCommandPath
    if (-not $scriptPath) {
        Write-Step 'Cannot register task: run the script as a file.' 'Err'
        exit 1
    }

    $taskName = 'Fix-Wsl-Network'
    $user     = "$env:USERDOMAIN\$env:USERNAME"
    $argLine  = '-NoProfile -ExecutionPolicy Bypass -File "{0}" -Distro "{1}"' -f $scriptPath, $Distro

    $action    = New-ScheduledTaskAction -Execute 'powershell.exe' -Argument $argLine
    $trigger   = New-ScheduledTaskTrigger -AtLogOn -User $user
    $trigger.Delay = 'PT30S'
    $principal = New-ScheduledTaskPrincipal -UserId $user -LogonType Interactive -RunLevel Highest
    $settings  = New-ScheduledTaskSettingsSet -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries `
                    -StartWhenAvailable -ExecutionTimeLimit (New-TimeSpan -Minutes 10)

    Unregister-ScheduledTask -TaskName $taskName -Confirm:$false -ErrorAction SilentlyContinue
    Register-ScheduledTask -TaskName $taskName -Action $action -Trigger $trigger -Principal $principal `
        -Settings $settings -Description 'Restore WSL2 portproxy/firewall/MTU for FitPulse CI/CD' -Force | Out-Null

    Set-Service -Name 'Tailscale' -StartupType Automatic
    Write-Step "Task '$taskName' registered for '$Distro' (at logon +30s)" 'Ok'
}

Write-Step '=== DONE ===' 'Ok'