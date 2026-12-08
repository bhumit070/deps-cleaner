# Installs deps-cleaner on Windows.
#   irm https://raw.githubusercontent.com/bhumit070/deps-cleaner/main/install.ps1 | iex
#
# Installs to %LOCALAPPDATA%\deps-cleaner and adds it to the user PATH.
# No administrator rights are needed.

$ErrorActionPreference = 'Stop'

$repo        = 'bhumit070/deps-cleaner'
$installDir  = Join-Path $env:LOCALAPPDATA 'deps-cleaner'
$binaryPath  = Join-Path $installDir 'deps-cleaner.exe'

# Only an amd64 build is published. Windows on ARM runs it through emulation.
$asset       = 'deps-cleaner-windows-amd64.exe'
$downloadUrl = "https://github.com/$repo/releases/latest/download/$asset"

function Test-InUserPath([string]$dir) {
    $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
    if (-not $userPath) { return $false }
    return ($userPath -split ';' | ForEach-Object { $_.TrimEnd('\') }) -contains $dir.TrimEnd('\')
}

if ((Test-Path $binaryPath) -and (Test-InUserPath $installDir)) {
    Write-Host "deps-cleaner is already installed at $binaryPath."
    Write-Host "To reinstall or upgrade, delete $installDir and run this script again."
    return
}

# Older PowerShell versions default to TLS 1.0, which GitHub rejects.
[Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12

New-Item -ItemType Directory -Force -Path $installDir | Out-Null
$tmpFile = Join-Path $installDir "$asset.download"

Write-Host "Downloading $asset..."
try {
    # Disabling the progress bar makes Invoke-WebRequest much faster on Windows PowerShell 5.
    $ProgressPreference = 'SilentlyContinue'
    Invoke-WebRequest -Uri $downloadUrl -OutFile $tmpFile -UseBasicParsing
    Move-Item -Force -Path $tmpFile -Destination $binaryPath
}
catch {
    Remove-Item -Force -ErrorAction SilentlyContinue $tmpFile
    Write-Error "Download failed: $downloadUrl`n$_"
    return
}

if (-not (Test-InUserPath $installDir)) {
    $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
    $newPath  = if ($userPath) { "$($userPath.TrimEnd(';'));$installDir" } else { $installDir }
    [Environment]::SetEnvironmentVariable('Path', $newPath, 'User')
    Write-Host "Added $installDir to your user PATH."
}

# Make it usable in the current session too.
if (($env:Path -split ';') -notcontains $installDir) {
    $env:Path = "$env:Path;$installDir"
}

$version = & $binaryPath --version
Write-Host "Installation completed: $version"
Write-Host "Open a new terminal to use 'deps-cleaner' everywhere."
