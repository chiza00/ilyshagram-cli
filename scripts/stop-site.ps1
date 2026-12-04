# Stops the detached static site server started by serve-site.ps1.
#
#   .\scripts\stop-site.ps1
#   .\scripts\stop-site.ps1 -Port 8124

[CmdletBinding()]
param(
    [int]$Port = 8124
)

$ErrorActionPreference = "Stop"

$listeners = netstat -ano | Select-String -Pattern "TCP\s+\S+:$Port\s+\S+\s+LISTENING\s+(\d+)"
if (-not $listeners) {
    Write-Host "Nothing is listening on port $Port."
    exit 0
}

$owners = $listeners | ForEach-Object { [int]$_.Matches[0].Groups[1].Value } | Sort-Object -Unique
foreach ($ownerPid in $owners) {
    Stop-Process -Id $ownerPid -Force -ErrorAction SilentlyContinue
    Write-Host "Stopped process $ownerPid on port $Port."
}
