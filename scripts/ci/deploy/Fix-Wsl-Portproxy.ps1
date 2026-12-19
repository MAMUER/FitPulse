#Requires -RunAsAdministrator
<#
.SYNOPSIS
    Restore WSL2 networking for FitPulse CI/CD: portproxy, firewall, MTU, Tailscale.
    Hang-safe edition: every wsl.exe call has a hard external timeout.

.DESCRIPTION
    - Detects the real eth0 IP of the distro (ignores k3s cni0/flannel and DNS-tunnel addresses)
    - Removes ALL stale portproxy rules for the managed ports on ANY listen address
    - Recreates them with correct listen -> connect port mapping (2222 -> 22 by default)
    - Verifies that the backend port is actually open inside WSL (fast TcpClient probe)
    - Opens the firewall for the tailnet only (100.64.0.0/10)
    - NEVER hangs: if WSL/systemd is stalled, calls are skipped after timeout;
      3 stalled calls in a row => script aborts and tells you to run: wsl --shutdown

.PARAMETER Distro
    WSL distro name. Empty = auto-detect (prefers Ubuntu, skips docker-desktop).

.PARAMETER PortMap
    listen port = connect port. Default: 2222->22, 6443->6443, 30300->30300, 30081->30081.

.PARAMETER Mtu
    eth0 MTU inside WSL. Default 1350.

.PARAMETER TimeoutSec
    Overall budget for waiting for the WSL eth0 IP. Default 180.

.PARAMETER WslTimeoutSec
    Hard timeout for a single wsl.exe call. Default 45.

.PARAMETER Restart
    Do a full 'wsl --shutdown' first (slow, kills running processes).

.PARAMETER RegisterTask
    Register a scheduled task that runs this script at logon (+30s delay).

.EXAMPLE
    .\Fix-Wsl-Portproxy.ps1
    .\Fix-Wsl-Portproxy.ps1 -Restart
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
    [int]$WslTimeoutSec = 45,
    [switch]$Restart,
    [switch]$RegisterTask
)

$ErrorActionPreference = 'Stop'
$env:WSL_UTF8 = '1'
$script:WslTimeouts = 0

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

function Invoke-WslSafe {
    <# Runs wsl.exe with a HARD timeout. Returns output string, or $null on timeout. #>
    param(
        [Parameter(Mandatory = $true)][string]$Command,
        [switch]$AsRoot,
        [int]$TimeoutSec = $script:WslTimeoutSec
    )

    $psi = New-Object System.Diagnostics.ProcessStartInfo
    $psi.FileName = 'wsl.exe'
    $psi.UseShellExecute = $false
    $psi.RedirectStandardOutput = $true
    $psi.RedirectStandardError = $true
    $psi.StandardOutputEncoding = [System.Text.Encoding]::UTF8
    $psi.StandardErrorEncoding  = [System.Text.Encoding]::UTF8
    $psi.CreateNoWindow = $true

    $al = New-Object System.Collections.Generic.List[string]
    if ($Distro)  { $al.Add('-d'); $al.Add($Distro) }
    if ($AsRoot)  { $al.Add('-u'); $al.Add('root') }
    $al.Add('-e'); $al.Add('sh'); $al.Add('-c'); $al.Add($Command)

    $psi.Arguments = ($al | ForEach-Object {
        if ($_ -match '[\s"]') { '"' + $_.Replace('"', '\"') + '"' } else { $_ }
    }) -join ' '

    $p = $null
    try {
        $p = [System.Diagnostics.Process]::Start($psi)
        $so = $p.StandardOutput.ReadToEndAsync()
        $se = $p.StandardError.ReadToEndAsync()
        $exited = $p.WaitForExit($TimeoutSec * 1000)

        if (-not $exited) {
            try { $p.Kill() } catch { }
            try { $p.WaitForExit(5000) } catch { }
            $script:WslTimeouts++
            Write-Step ("  wsl.exe timed out after {0}s (VM/systemd stalled?) - call skipped [{1}/3]" -f $TimeoutSec, $script:WslTimeouts) 'Warn'
            if ($script:WslTimeouts -ge 3) {
                Write-Step 'WSL looks completely stalled. Recover with:' 'Err'
                Write-Step '  wsl --shutdown' 'Err'
                Write-Step '  then re-run this script' 'Err'
                exit 3
            }
            return $null
        }

        $out = (@($so.Result, $se.Result) | Where-Object { $_ }) -join "`n"
        return $out.Trim()
    }
    finally {
        if ($p) { try { $p.Dispose() } catch { } }
    }
}

function Test-TcpPort {
    param([string]$Address, [int]$Port, [int]$TimeoutMs = 3000)
    $c = $null
    try {
        $c = New-Object System.Net.Sockets.TcpClient
        $iar = $c.BeginConnect($Address, $Port, $null, $null)
        $ok = $iar.AsyncWaitHandle.WaitOne($TimeoutMs, $false)
        if ($ok -and $c.Connected) { try { $c.EndConnect($iar) } catch { }; return $true }
        return $false
    }
    catch { return $false }
    finally { if ($c) { try { $c.Close() } catch { } } }
}

function Wait-WslIp {
    param([int]$TimeoutSec = 180)

    $deadline = (Get-Date).AddSeconds($TimeoutSec)
    Invoke-WslSafe -Command 'true' -TimeoutSec 30 | Out-Null

    while ((Get-Date) -lt $deadline) {
        $raw = Invoke-WslSafe -Command 'ip -o -4 addr show dev eth0 scope global 2>/dev/null' -TimeoutSec 20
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

if ($Restart) {
    Write-Step '=== [1/6] Restart WSL ==='
    & wsl.exe --shutdown 2>&1 | Out-Null
    Start-Sleep -Seconds 3
} else {
    Write-Step '=== [1/6] Wake WSL (no shutdown) ==='
    Invoke-WslSafe -Command 'true' -TimeoutSec 30 | Out-Null
}

Write-Step '=== [2/6] WSL IP (eth0) ==='
$wslIp = Wait-WslIp -TimeoutSec $TimeoutSec
if ([string]::IsNullOrWhiteSpace($wslIp)) {
    Write-Step 'No eth0 IPv4 found. Diagnostics:' 'Err'
    Write-Step ("  ip addr : '" + (Invoke-WslSafe -Command 'ip -4 addr 2>/dev/null' -TimeoutSec 20) + "'") 'Err'
    Write-Step '  Check: wsl -l -v   /   wsl --set-default Ubuntu-26.04' 'Err'
    exit 1
}
Write-Step "WSL IP: $wslIp" 'Ok'

Write-Step '=== [3/6] WSL services (ssh, k3s) ==='
$init = Invoke-WslSafe -Command 'ps -p 1 -o comm= 2>/dev/null' -TimeoutSec 20
if ($null -ne $init -and $init -notmatch 'systemd') {
    Write-Step 'systemd is not PID 1 - systemctl will not work.' 'Warn'
    Write-Step '  Add to /etc/wsl.conf:  [boot]  systemd=true   then: wsl --shutdown' 'Warn'
}

$svcCmd = 'for s in ssh.socket ssh.service k3s; do ' +
          'systemctl is-enabled "$s" >/dev/null 2>&1 || systemctl enable "$s" >/dev/null 2>&1; ' +
          'systemctl is-active "$s" >/dev/null 2>&1 || systemctl start --no-block "$s" >/dev/null 2>&1; ' +
          'done; ' +
          'i=0; while [ "$i" -lt 15 ]; do ' +
          '[ "$(systemctl is-active k3s 2>/dev/null)" = "active" ] && break; ' +
          'i=$((i+1)); sleep 2; ' +
          'done; ' +
          'systemctl is-active ssh.socket ssh.service k3s 2>/dev/null; true'
$svcState = Invoke-WslSafe -Command $svcCmd -TimeoutSec 90
if ($null -eq $svcState) {
    Write-Step '  service state unknown (call timed out) - continuing, portproxy will still be fixed' 'Warn'
} else {
    Write-Step ("  ssh/k3s: " + ($svcState -replace '\s+', ' ')) 'Ok'
}

Write-Step '=== [4/6] Portproxy (cleanup + rebuild + verify) ==='
$iph = Get-Service -Name iphlpsvc -ErrorAction SilentlyContinue
if ($iph -and $iph.Status -ne 'Running') {
    Set-Service -Name iphlpsvc -StartupType Automatic
    Start-Service -Name iphlpsvc
    Write-Step '  IP Helper (iphlpsvc) started' 'Ok'
}

$listenPorts = @($PortMap.Keys | ForEach-Object { [int]$_ } | Sort-Object)
Clear-StalePortProxy -ListenPorts $listenPorts

$badBackends = @()
foreach ($lp in $listenPorts) {
    $cp = [int]$PortMap["$lp"]

    & netsh.exe interface portproxy add v4tov4 listenport=$lp listenaddress=0.0.0.0 connectport=$cp connectaddress=$wslIp 2>&1 | Out-Null
    Write-Step "  0.0.0.0:$lp -> ${wslIp}:$cp" 'Ok'

    if (Test-TcpPort -Address $wslIp -Port $cp) {
        Write-Step "    backend ${wslIp}:$cp reachable" 'Ok'
    } else {
        Write-Step "    backend ${wslIp}:$cp NOT listening - service inside WSL is down" 'Warn'
        $badBackends += $cp
    }
}

Write-Step '=== [5/6] Firewall (tailnet + Tailscale UDP) ==='
foreach ($lp in $listenPorts) {
    Set-TailnetFirewallRule -Port $lp -Description "FitPulse CI/CD: WSL port $lp from Tailscale only"
}

$tsRuleName = "Allow Tailscale UDP 41641 (P2P)"
Get-NetFirewallRule -DisplayName $tsRuleName -ErrorAction SilentlyContinue |
    Remove-NetFirewallRule -ErrorAction SilentlyContinue
New-NetFirewallRule -DisplayName $tsRuleName -Direction Inbound -LocalPort 41641 -Protocol UDP `
    -Action Allow -RemoteAddress Any -Profile Any -Description "Allow Tailscale UDP traffic for direct P2P hole-punching" | Out-Null
Write-Step "  firewall: $tsRuleName (UDP)" 'Ok'

Write-Step '=== [6/6] MTU + Tailscale ==='
Invoke-WslSafe -Command "ip link set dev eth0 mtu $Mtu 2>/dev/null; true" -TimeoutSec 20 | Out-Null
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
$tsIp = (& tailscale.exe ip -4 2>$null) -join ' '
if ($tsIp) {
    Write-Step "  Tailscale IP: $tsIp" 'Ok'
    Write-Step "  Test from Windows : ssh -p 2222 mihni@127.0.0.1" 'Info'
    Write-Step "  Test from tailnet : ssh -p 2222 mihni@$tsIp" 'Info'
} else {
    Write-Step '  tailscale ip -4 returned nothing (not logged in?)' 'Warn'
}

$listeners = Invoke-WslSafe -Command 'ss -tln 2>/dev/null' -TimeoutSec 20
if ($listeners) {
    Write-Step '  WSL listeners:' 'Info'
    Write-Step $listeners 'Info'
}

if ($badBackends.Count -gt 0) {
    Write-Step ("WARNING: backends not listening inside WSL: " + ($badBackends -join ', ')) 'Warn'
    Write-Step '  portproxy rules are correct, but the services must be started inside WSL' 'Warn'
}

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