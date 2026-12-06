#Requires -RunAsAdministrator
<#
.SYNOPSIS
  Restore WSL2 networking for FitPulse CI/CD: portproxy, firewall, MTU, Tailscale.

.DESCRIPTION
  After `wsl --shutdown`/reboot WSL gets a new IP, and GitHub Actions connects to the
  k3s API and SSH over the Tailscale address. This script forwards ports, opens the
  firewall only for the tailnet (100.64.0.0/10), sets MTU and ensures Tailscale runs.

.PARAMETER Distro
  WSL distro name (default = default distro).

.PARAMETER RegisterTask
  Register a scheduled task (at logon and boot) + enable Tailscale autostart.
#>
[CmdletBinding()]
param(
    [string]$Distro = "",
    [switch]$RegisterTask
)

$ErrorActionPreference = 'Stop'

function Write-Step { param([string]$Message,[ValidateSet('Info','Ok','Warn','Err','Cyan')]$Level='Info')
    $c = switch ($Level) { 'Ok'{ 'Green' } 'Warn'{ 'Yellow' } 'Err'{ 'Red' } default { 'Cyan' } }
    Write-Host $Message -ForegroundColor $c
}

function Invoke-WslRoot { param([Parameter(Mandatory=$true)][string]$BashCommand)
    if ($Distro) { return & wsl -d $Distro -u root -e bash -c $BashCommand 2>&1 }
    return & wsl -u root -e bash -c $BashCommand 2>&1
}

function New-FirewallRuleIfMissing { param([int]$Port,[string]$Description)
    $name = "Allow WSL port $Port (Tailscale only)"
    Get-NetFirewallRule -DisplayName $name -ErrorAction SilentlyContinue | Remove-NetFirewallRule -ErrorAction SilentlyContinue
    New-NetFirewallRule -DisplayName $name -Direction Inbound -LocalPort $Port -Protocol TCP `
        -Action Allow -RemoteAddress @('100.64.0.0/10') -Profile Any -Description $Description | Out-Null
    Write-Step "Firewall OK: $name" 'Ok'
}

Write-Step '=== [1/5] Restart WSL ==='
& wsl --shutdown 2>&1 | Out-Null
Start-Sleep -Seconds 5

Write-Step '=== [2/5] WSL IP ==='
$rawIp = (& wsl hostname -I) -join ' '
$wslIp = ($rawIp.Trim() -split '\s+')[0]
if ([string]::IsNullOrWhiteSpace($wslIp)) { Write-Step 'No WSL IP' 'Err'; exit 1 }
Write-Step "WSL IP: $wslIp" 'Ok'

Write-Step '=== [3/5] WSL services (ssh, k3s) ==='
$sshCmd = 'systemctl is-enabled ssh >/dev/null 2>&1 || systemctl enable ssh 2>/dev/null || true; systemctl is-active ssh >/dev/null 2>&1 || systemctl start ssh 2>/dev/null || true'
$k3sCmd = 'systemctl is-enabled k3s >/dev/null 2>&1 || systemctl enable k3s 2>/dev/null || true; systemctl is-active k3s >/dev/null 2>&1 || systemctl start k3s 2>/dev/null || true'
Invoke-WslRoot $sshCmd | Out-Null
Invoke-WslRoot $k3sCmd | Out-Null
Write-Step 'ssh/k3s enabled/started' 'Ok'

Write-Step '=== [4/5] Portproxy + firewall ==='
$ports = @(2222, 6443, 30300, 30081)
foreach ($port in $ports) {
    & netsh interface portproxy delete v4tov4 listenport=$port listenaddress=0.0.0.0 2>&1 | Out-Null
    & netsh interface portproxy add v4tov4 listenport=$port listenaddress=0.0.0.0 connectport=$port connectaddress=$wslIp 2>&1 | Out-Null
    Write-Step "portproxy 0.0.0.0:$port -> ${wslIp}:$port" 'Ok'
}
New-FirewallRuleIfMissing -Port 2222 -Description 'SSH to WSL from Tailscale only'
New-FirewallRuleIfMissing -Port 6443 -Description 'k3s API from Tailscale only'
New-FirewallRuleIfMissing -Port 30300 -Description 'Grafana NodePort from Tailscale only'

Write-Step '=== [5/5] MTU + Tailscale ==='
$mtuCmd = 'ip link set dev eth0 mtu 1350 2>/dev/null || true'
Invoke-WslRoot $mtuCmd | Out-Null
$ts = Get-Service -Name 'Tailscale' -ErrorAction SilentlyContinue
if (-not $ts) { Write-Step 'Tailscale service not found' 'Err'; exit 1 }
if ($ts.Status -ne 'Running') { Start-Service -Name 'Tailscale' -ErrorAction SilentlyContinue; Start-Sleep 5 }
$tsIp = (& tailscale ip -4 2>$null) -join ''
Write-Step "Tailscale IP: $tsIp" 'Ok'

if ($RegisterTask) {
    $scriptPath = $MyInvocation.MyCommand.Path
    $taskName = 'Fix-Wsl-Network'
    $argument = "-NoProfile -ExecutionPolicy Bypass -File `"$scriptPath`""
    $action = New-ScheduledTaskAction -Execute 'PowerShell.exe' -Argument $argument
    $t1 = New-ScheduledTaskTrigger -AtLogOn
    $t2 = New-ScheduledTaskTrigger -AtStartup
    $principal = New-ScheduledTaskPrincipal -UserId "$env:USERDOMAIN\$env:USERNAME" -LogonType Interactive -RunLevel Highest
    Unregister-ScheduledTask -TaskName $taskName -Confirm:$false -ErrorAction SilentlyContinue
    Register-ScheduledTask -TaskName $taskName -Action $action -Trigger $t1,$t2 -Principal $principal `
        -Description 'Restore WSL2 portproxy/firewall/MTU for FitPulse CI/CD' -Force | Out-Null
    Set-Service -Name 'Tailscale' -StartupType Automatic -ErrorAction SilentlyContinue
    Write-Step "Task '$taskName' + Tailscale autostart registered" 'Ok'
}

Write-Step '=== DONE ===' 'Ok'