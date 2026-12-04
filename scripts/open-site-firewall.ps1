# Adds the inbound rule for the static site on TCP 8124.
# Run this from an elevated PowerShell once. The server itself does not need
# administrator rights.

[CmdletBinding()]
param(
    [int]$Port = 8124
)

$ErrorActionPreference = "Stop"

$name = "IlyshaGram CLI website (TCP $Port)"
$result = Join-Path $env:TEMP "igcli-firewall-result.txt"

try {
    $existing = Get-NetFirewallRule -DisplayName $name -ErrorAction SilentlyContinue
    if ($existing) {
        Remove-NetFirewallRule -DisplayName $name
    }

    New-NetFirewallRule `
        -DisplayName $name `
        -Description "Static igcli site on the Radmin VPN network" `
        -Direction Inbound `
        -Action Allow `
        -Protocol TCP `
        -LocalPort $Port `
        -Profile Private `
        -RemoteAddress "26.0.0.0/8" | Out-Null

    "OK: allowed TCP $Port from 26.0.0.0/8 on the Private profile." | Set-Content -Encoding utf8 $result
    Write-Host "Allowed TCP $Port from 26.0.0.0/8 on the Private profile."
} catch {
    "ERROR: $_" | Set-Content -Encoding utf8 $result
    throw
}
