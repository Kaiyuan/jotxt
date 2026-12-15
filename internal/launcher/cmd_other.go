//go:build !windows

package launcher

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"
)

// runWindowsApp is never reached on non-Windows builds; the foreground path in
// cmdRun handles Unix signals directly.
func runWindowsApp(ctx context.Context, cancel context.CancelFunc, signalCh <-chan os.Signal, errCh <-chan error, cfg Config, rt RuntimeConfig, version string, iconPNG []byte, out, errOut io.Writer) int {
	select {
	case err := <-errCh:
		cancel()
		if err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
		return 0
	case <-signalCh:
		cancel()
		select {
		case <-errCh:
		case <-time.After(8 * time.Second):
		}
		return 0
	}
}
