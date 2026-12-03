package updater

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// CanSelfUpdate reports whether this platform supports replacing the running
// executable. Q-Reminder currently ships portable Windows builds.
func CanSelfUpdate() bool { return runtime.GOOS == "windows" }

// ApplyAndRestart writes a small PowerShell helper that waits for this process
// to exit, replaces the executable with downloaded, and starts the new build.
// The application should call Quit immediately after a successful call.
func ApplyAndRestart(downloaded string) error {
	if runtime.GOOS != "windows" {
		return errors.New("automatic update install is only supported on Windows")
	}
	if strings.TrimSpace(downloaded) == "" {
		return errors.New("no downloaded update to install")
	}
	newExe, err := filepath.Abs(downloaded)
	if err != nil {
		return err
	}
	if _, err := os.Stat(newExe); err != nil {
		return fmt.Errorf("downloaded update not found: %w", err)
	}

	current, err := os.Executable()
	if err != nil {
		return fmt.Errorf("locate running executable: %w", err)
	}
	current, _ = filepath.Abs(current)
	if strings.EqualFold(current, newExe) {
		return errors.New("downloaded file is the running executable")
	}

	// Fail before the app quits if the install location is read-only (for
	// example Program Files without elevation).
	probe, err := os.CreateTemp(filepath.Dir(current), ".q-reminder-write-test-*")
	if err != nil {
		return fmt.Errorf("cannot write next to the current executable: %w", err)
	}
	probePath := probe.Name()
	_ = probe.Close()
	_ = os.Remove(probePath)

	scriptPath := filepath.Join(os.TempDir(), "q-reminder-update-"+strconv.Itoa(os.Getpid())+".ps1")
	script := buildUpdateScript(os.Getpid(), newExe, current, scriptPath)
	// A UTF-8 BOM makes Windows PowerShell 5.1 decode non-ASCII paths correctly.
	content := append([]byte{0xEF, 0xBB, 0xBF}, []byte(script)...)
	if err := os.WriteFile(scriptPath, content, 0o600); err != nil {
		return fmt.Errorf("write update helper: %w", err)
	}

	cmd := exec.Command("powershell.exe",
		"-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass",
		"-WindowStyle", "Hidden", "-File", scriptPath)
	if err := cmd.Start(); err != nil {
		os.Remove(scriptPath)
		return fmt.Errorf("start update helper: %w", err)
	}
	return nil
}

func buildUpdateScript(pid int, newExe, currentExe, scriptPath string) string {
	return fmt.Sprintf(`$ErrorActionPreference = 'SilentlyContinue'
$pidToWait = %d
while (Get-Process -Id $pidToWait -ErrorAction SilentlyContinue) {
    Start-Sleep -Milliseconds 350
}
Start-Sleep -Milliseconds 500
$copied = $false
for ($i = 0; $i -lt 20; $i++) {
    try {
        Copy-Item -LiteralPath %s -Destination %s -Force -ErrorAction Stop
        $copied = $true
        break
    } catch {
        Start-Sleep -Milliseconds 500
    }
}
Start-Process -FilePath %s
Start-Sleep -Milliseconds 500
Remove-Item -LiteralPath %s -Force
if (-not $copied) {
    exit 1
}
`, pid, psQuote(newExe), psQuote(currentExe), psQuote(currentExe), psQuote(scriptPath))
}

func psQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

// CleanupDownloaded removes a stale downloaded update file.
func CleanupDownloaded(path string) {
	if path == "" {
		return
	}
	_ = os.Remove(path)
}
