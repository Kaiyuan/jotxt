//go:build !windows

package platform

// RunTray is only implemented on Windows. On other systems the server stays
// in the foreground or runs as a detached daemon managed with start/stop.
func RunTray(TrayOptions) error {
	return ErrNotSupported
}
