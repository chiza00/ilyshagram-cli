# Serves the static igcli site on the Radmin VPN address.
#
#   .\scripts\serve-site.ps1
#   .\scripts\serve-site.ps1 -Bind 0.0.0.0 -Port 8124
#
# Find the Radmin address with: Get-NetIPAddress -InterfaceAlias "Radmin VPN"

[CmdletBinding()]
param(
    [string]$Bind = "",
    [int]$Port = 8124
)

$ErrorActionPreference = "Stop"

$root = Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Path)
$site = Join-Path $root "site"
$python = (Get-Command python.exe -ErrorAction Stop).Source

if (-not $Bind) {
    $radmin = Get-NetIPAddress -InterfaceAlias "Radmin VPN" -AddressFamily IPv4 -ErrorAction SilentlyContinue |
        Select-Object -First 1
    if ($radmin) {
        $Bind = $radmin.IPAddress
    } else {
        $Bind = "0.0.0.0"
        Write-Warning "The Radmin VPN adapter was not found; serving on every interface."
    }
}

if (-not (Test-Path (Join-Path $site "index.html"))) {
    throw "site/index.html was not found under $root"
}

Write-Host "Serving $site"
Write-Host "Open: http://${Bind}:$Port/"
Write-Host "Keep this window open while somebody is reading the site."
Write-Host ""

& $python -m http.server $Port --bind $Bind --directory $site
