# Q-Reminder build script
#
# Usage:
#   .\build.ps1                     # release build (no console window)
#   .\build.ps1 -Console            # debug build with a console for logs
#   .\build.ps1 -Version 1.2.0      # embed a version number
#   .\build.ps1 -Test               # run all tests first
#
# Requirements: Go 1.23+ and a C compiler (MinGW-w64 / MSYS2 UCRT64) because
# the SQLite driver uses CGO.

[CmdletBinding()]
param(
    [string]$Version = "1.0.0",
    [string]$Go = "",
    [switch]$Console,
    [switch]$NoIcon,
    [switch]$Test
)

$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location $root

function Resolve-Go {
    if ($Go) {
        if (-not (Test-Path -LiteralPath $Go)) { throw "Go executable not found: $Go" }
        return (Resolve-Path -LiteralPath $Go).Path
    }
    if ($env:QREMINDER_GO -and (Test-Path -LiteralPath $env:QREMINDER_GO)) {
        return (Resolve-Path -LiteralPath $env:QREMINDER_GO).Path
    }
    $cmd = Get-Command go -ErrorAction SilentlyContinue
    if ($cmd) { return $cmd.Source }
    foreach ($candidate in @(
        "$env:ProgramFiles\Go\bin\go.exe",
        "$env:LOCALAPPDATA\Programs\Go\bin\go.exe",
        "C:\Go\bin\go.exe"
    )) {
        if ($candidate -and (Test-Path -LiteralPath $candidate)) { return $candidate }
    }
    throw "Go was not found. Install Go 1.23+ or pass -Go C:\path\to\go.exe"
}

$goExe = Resolve-Go
$env:CGO_ENABLED = "1"
# Use the installed toolchain rather than silently downloading another one.
if (-not $env:GOTOOLCHAIN) { $env:GOTOOLCHAIN = "local" }

# Derive GOROOT from the selected go.exe so a stale GOROOT environment
# variable cannot break the build.
$goRootCandidate = Split-Path -Parent (Split-Path -Parent $goExe)
if (Test-Path -LiteralPath (Join-Path $goRootCandidate "src\runtime")) {
    $env:GOROOT = $goRootCandidate
}

function Resolve-Gcc {
    $cmd = Get-Command gcc -ErrorAction SilentlyContinue
    if ($cmd) { return $cmd.Source }
    foreach ($dir in @(
        "C:\msys64\ucrt64\bin",
        "C:\msys64\mingw64\bin",
        "C:\TDM-GCC-64\bin",
        "C:\mingw64\bin"
    )) {
        $candidate = Join-Path $dir "gcc.exe"
        if (Test-Path -LiteralPath $candidate) {
            $env:Path = "$dir;$env:Path"
            return $candidate
        }
    }
    return $null
}

$gcc = Resolve-Gcc
if (-not $gcc) {
    throw "A C compiler is required for github.com/mattn/go-sqlite3. Install MSYS2 (UCRT64) and add C:\msys64\ucrt64\bin to PATH."
}
Write-Host "Using Go : $goExe"
Write-Host "Using gcc: $gcc"

if ($Test) {
    Write-Host "`nRunning tests..."
    # The root package is validated by the build below; testing it as a test
    # binary would force an unnecessary second cgo/OpenGL link.
    & $goExe test ./internal/...
    if ($LASTEXITCODE -ne 0) { throw "Tests failed." }
}

# ---------------------------------------------------------------- icon + syso
if (-not $NoIcon) {
    $ico = Join-Path $root "Q-Reminder.ico"
    $png = Join-Path $root "Q-Reminder.png"
    $needIco = (-not (Test-Path -LiteralPath $ico))
    if (-not $needIco -and (Test-Path -LiteralPath $png)) {
        $needIco = (Get-Item -LiteralPath $png).LastWriteTimeUtc -gt (Get-Item -LiteralPath $ico).LastWriteTimeUtc
    }
    if ($needIco) {
        Write-Host "Generating Q-Reminder.ico..."
        & $goExe run ./tools/makeicon Q-Reminder.png Q-Reminder.ico
        if ($LASTEXITCODE -ne 0) { throw "Could not generate the Windows icon." }
    }

    $windres = $null
    $windresCmd = Get-Command windres -ErrorAction SilentlyContinue
    if ($windresCmd) {
        $windres = $windresCmd.Source
    } else {
        $gccDir = Split-Path -Parent $gcc
        foreach ($candidate in @(
            (Join-Path $gccDir "windres.exe"),
            "C:\msys64\ucrt64\bin\windres.exe",
            "C:\msys64\mingw64\bin\windres.exe"
        )) {
            if (Test-Path -LiteralPath $candidate) { $windres = $candidate; break }
        }
    }

    if ($windres) {
        $parts = @(0, 0, 0, 0)
        $numeric = ($Version.TrimStart("v") -split "[-+]")[0]
        $segments = $numeric.Split(".")
        for ($i = 0; $i -lt 4 -and $i -lt $segments.Length; $i++) {
            $n = 0
            if ([int]::TryParse($segments[$i], [ref]$n)) { $parts[$i] = $n }
        }
        $tuple = $parts -join ","
        $icoForward = ((Resolve-Path -LiteralPath $ico).Path -replace "\\", "/")

        $buildDir = Join-Path $root ".build"
        New-Item -ItemType Directory -Force -Path $buildDir | Out-Null
        $rcPath = Join-Path $buildDir "app.rc"
        $rc = @"
1 ICON "$icoForward"

1 VERSIONINFO
FILEVERSION $tuple
PRODUCTVERSION $tuple
FILEFLAGSMASK 0x3fL
FILEFLAGS 0x0L
FILEOS 0x40004L
FILETYPE 0x1L
FILESUBTYPE 0x0L
BEGIN
    BLOCK "StringFileInfo"
    BEGIN
        BLOCK "040904b0"
        BEGIN
            VALUE "CompanyName", "Quotient52"
            VALUE "FileDescription", "Q-Reminder - lightweight desktop reminders"
            VALUE "FileVersion", "$Version"
            VALUE "InternalName", "Q-Reminder"
            VALUE "OriginalFilename", "Q-Reminder.exe"
            VALUE "ProductName", "Q-Reminder"
            VALUE "ProductVersion", "$Version"
        END
    END
    BLOCK "VarFileInfo"
    BEGIN
        VALUE "Translation", 0x409, 1200
    END
END
"@
        Set-Content -LiteralPath $rcPath -Value $rc -Encoding ASCII
        $syso = Join-Path $root "rsrc_windows_amd64.syso"
        if (Test-Path -LiteralPath $syso) { Remove-Item -LiteralPath $syso -Force }
        Write-Host "Embedding executable icon and version info..."
        & $windres -i $rcPath -o $syso -O coff
        if ($LASTEXITCODE -ne 0) {
            Write-Warning "windres failed; building without an executable icon."
            if (Test-Path -LiteralPath $syso) { Remove-Item -LiteralPath $syso -Force }
        }
    } else {
        Write-Warning "windres was not found; the window/tray icon still works, but the .exe icon will be generic."
    }
}


# ---------------------------------------------------------------------- build
$commit = "dev"
$git = Get-Command git -ErrorAction SilentlyContinue
if ($git) {
    $candidate = & $git.Source -C $root rev-parse --short HEAD 2>$null
    if ($LASTEXITCODE -eq 0 -and $candidate) { $commit = $candidate.Trim() }
}
$buildDate = (Get-Date).ToUniversalTime().ToString("yyyy-MM-ddTHH:mm:ssZ")
$ldflags = @(
    "-s", "-w",
    "-X", "github.com/quotient52/q-reminder/internal/version.Version=$Version",
    "-X", "github.com/quotient52/q-reminder/internal/version.Commit=$commit",
    "-X", "github.com/quotient52/q-reminder/internal/version.BuildDate=$buildDate"
)
if (-not $Console) { $ldflags += "-H=windowsgui" }

Write-Host "`nBuilding Q-Reminder $Version ($commit)..."
$out = Join-Path $root "Q-Reminder.exe"
& $goExe build -trimpath -buildvcs=false -ldflags ($ldflags -join " ") -o $out .
if ($LASTEXITCODE -ne 0) { throw "go build failed." }

$file = Get-Item -LiteralPath $out
$hash = (Get-FileHash -LiteralPath $out -Algorithm SHA256).Hash
Write-Host ""
Write-Host "Built: $($file.FullName)"
Write-Host "Size : $([math]::Round($file.Length / 1MB, 2)) MB"
Write-Host "SHA256: $hash"

