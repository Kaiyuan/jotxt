//go:build !windows

package platform

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
)

func DocumentsDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Documents"), nil
}

func IsTerminal() bool {
	info, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

// EnsureConsole is a no-op outside Windows, where the inherited standard
// streams are already the terminal.
func EnsureConsole() bool { return IsTerminal() }

func OpenBrowser(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	return cmd.Start()
}

func detachedSysProcAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{Setsid: true}
}

func StartDetached(cmd *exec.Cmd) error {
	prepareDetached(cmd)
	return cmd.Start()
}

func ProcessAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	err := syscall.Kill(pid, 0)
	if err == nil {
		return true
	}
	return errors.Is(err, syscall.EPERM)
}

func StopProcess(pid int) error {
	if pid <= 0 {
		return os.ErrProcessDone
	}
	return syscall.Kill(pid, syscall.SIGTERM)
}

func CreateDesktopShortcut(string) (string, error) {
	return "", ErrNotSupported
}

func HideConsole() {}

func ReplaceExecutable(exe, staged string, restart bool) (bool, error) {
	if err := os.Chmod(staged, 0o755); err != nil {
		return false, err
	}
	if err := os.Rename(staged, exe); err != nil {
		return false, err
	}
	return false, nil
}

func CleanupOldExecutable(string) {}

// ScheduleRestartAfterExit starts a fresh JOTXT process just after this one
// exits. It is used by the tray updater on non-Windows platforms.
func ScheduleRestartAfterExit(exe string) error {
	cmd := exec.Command("sh", "-c", `sleep 1; exec "$1" start`, "sh", exe)
	cmd.Env = os.Environ()
	return StartDetached(cmd)
}
