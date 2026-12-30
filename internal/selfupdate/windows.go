//go:build windows

package selfupdate

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

func init() {
	applyPlatform = applyWindows
}

// applyWindows swaps the running exe for newExePath and relaunches it.
//
// Windows won't let a running exe be deleted or overwritten while it's
// still executing, but it will let it be renamed out of the way (confirmed
// via multiple Windows self-update write-ups, and the same trick every
// Windows self-updating Go tool uses) -- so the swap happens in a tiny
// detached helper script that waits a couple of seconds for this process
// to exit and release its lock, renames the new build into place, and
// relaunches it.
func applyWindows(newExePath string) error {
	currentExe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("locating the running executable: %w", err)
	}
	currentExe, err = filepath.Abs(currentExe)
	if err != nil {
		return fmt.Errorf("resolving the running executable path: %w", err)
	}

	script := fmt.Sprintf(`@echo off
ping -n 3 127.0.0.1 >nul
move /y "%s" "%s" >nul
start "" "%s"
del "%%~f0"
`, newExePath, currentExe, currentExe)

	scriptPath := filepath.Join(os.TempDir(), "ark-update-apply.bat")
	if err := os.WriteFile(scriptPath, []byte(script), 0o644); err != nil {
		return fmt.Errorf("writing the update helper script: %w", err)
	}

	cmd := exec.Command("cmd", "/C", scriptPath)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("starting the update helper: %w", err)
	}
	return nil
}
