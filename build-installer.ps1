# Builds the Q-Reminder Windows installer with Inno Setup 6.
# Run .\build.ps1 first so Q-Reminder.exe exists.

$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location $root

if (-not (Test-Path "Q-Reminder.exe")) {
    throw "Q-Reminder.exe not found. Run .\build.ps1 first."
}

$candidates = @(
    "$env:LOCALAPPDATA\Programs\Inno Setup 6\ISCC.exe",
    "$env:ProgramFiles\Inno Setup 6\ISCC.exe",
    "${env:ProgramFiles(x86)}\Inno Setup 6\ISCC.exe"
)
$iscc = $candidates | Where-Object { Test-Path -LiteralPath $_ } | Select-Object -First 1
if (-not $iscc) {
    throw "Inno Setup 6 (ISCC.exe) not found. Install it from https://jrsoftware.org/isinfo.php."
}

Write-Host "Compiling installer with $iscc"
& $iscc "installer\Q-Reminder.iss"
if ($LASTEXITCODE -ne 0) { throw "Installer compilation failed." }

Get-ChildItem "dist\Q-Reminder-Setup-*.exe" | ForEach-Object {
    Write-Host "Built: $($_.FullName) ($([math]::Round($_.Length / 1MB, 2)) MB)"
}
