// Package platform contains the small operating-system integration points
// used by the JOTXT launcher: documents/desktop folders, terminal detection,
// background process management, browser launching, shortcuts, and the
// Windows tray icon.
package platform

import (
	"errors"
	"os/exec"
)

// TrayOptions configures the Windows notification-area icon.
type TrayOptions struct {
	URL      string
	Labels   TrayLabels
	IconPNG  []byte
	OnUpdate func() (title, message string, restart bool)
}

// TrayLabels are localized labels for the Windows tray menu and notifications.
type TrayLabels struct {
	Tooltip string
	Open    string
	Update  string
	Exit    string
}

// ErrNotSupported is returned by platform integrations that only exist on
// Windows.
var ErrNotSupported = errors.New("not supported on this operating system")

func prepareDetached(cmd *exec.Cmd) {
	cmd.SysProcAttr = detachedSysProcAttr()
}
