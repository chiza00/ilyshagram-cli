# Builds igcli and puts it on the user's PATH.
#
#   .\scripts\install-windows.ps1
#   .\scripts\install-windows.ps1 -Version 1.0.1
#
# The binary goes to %LOCALAPPDATA%\Programs\IlyshaGram\igcli.exe. Open a new
# terminal after the first install so the updated PATH is picked up.

[CmdletBinding()]
param(
    [string]$Version = "1.0.0"
)

$ErrorActionPreference = "Stop"

$root = Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Path)
$installDir = Join-Path $env:LOCALAPPDATA "Programs\IlyshaGram"
$target = Join-Path $installDir "igcli.exe"

function Find-Go {
    $cmd = Get-Command go.exe -ErrorAction SilentlyContinue
    if ($cmd) { return $cmd.Source }
    $candidates = @(
        "C:\Program Files\Go\bin\go.exe",
        (Join-Path $env:LOCALAPPDATA "Programs\Go\bin\go.exe")
    )
    foreach ($c in $candidates) {
        if (Test-Path $c) { return $c }
    }
    throw "Go 1.26+ is required. Install it with: winget install GoLang.Go"
}

$go = Find-Go
New-Item -ItemType Directory -Force -Path $installDir | Out-Null

$running = Get-Process igcli -ErrorAction SilentlyContinue
if ($running) {
    Write-Host "igcli is running (pid $($running.Id -join ', ')); close it before reinstalling." -ForegroundColor Yellow
    exit 1
}

Push-Location $root
try {
    Write-Host "Building igcli $Version ..."
    & $go build -trimpath -ldflags "-s -w -X github.com/ilyashagram/igcli/internal/version.Version=$Version" -o $target ./cmd/igcli
    if ($LASTEXITCODE -ne 0) { throw "go build failed with exit $LASTEXITCODE" }
} finally {
    Pop-Location
}

$userPath = [Environment]::GetEnvironmentVariable("Path", "User")
$parts = @()
if ($userPath) { $parts = $userPath -split ';' | Where-Object { $_ -ne '' } }
if ($parts -notcontains $installDir) {
    $newPath = (@($installDir) + $parts) -join ';'
    [Environment]::SetEnvironmentVariable("Path", $newPath, "User")
    Write-Host "Added $installDir to the user PATH."
} else {
    Write-Host "$installDir is already on the user PATH."
}

$env:Path = $installDir + ";" + $env:Path
Write-Host ""
Write-Host "Installed: $target" -ForegroundColor Green
& $target version
Write-Host ""
Write-Host "Open a new terminal and run: igcli" -ForegroundColor Cyan
