//go:build windows

package launcher

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"jotxt/internal/platform"
)

func runWindowsApp(ctx context.Context, cancel context.CancelFunc, signalCh <-chan os.Signal, errCh <-chan error, cfg Config, rt RuntimeConfig, version string, iconPNG []byte, out, errOut io.Writer) int {
	lang := cfg.Language
	trayDone := make(chan error, 1)
	go func() {
		trayDone <- platform.RunTray(platform.TrayOptions{
			URL:     rt.URL(),
			IconPNG: iconPNG,
			Labels: platform.TrayLabels{
				Tooltip: text(lang, "tray.tooltip"),
				Open:    text(lang, "tray.open"),
				Update:  text(lang, "tray.update"),
				Exit:    text(lang, "tray.exit"),
			},
			OnUpdate: func() (string, string, bool) {
				return runTrayUpdate(cfg, rt, version)
			},
		})
	}()

	select {
	case err := <-errCh:
		cancel()
		if err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
		return 0
	case err := <-trayDone:
		cancel()
		select {
		case serverErr := <-errCh:
			if serverErr != nil {
				fmt.Fprintln(errOut, serverErr)
				return 1
			}
		case <-time.After(5 * time.Second):
		}
		if err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
		return 0
	case <-signalCh:
		fmt.Fprintln(out, text(lang, "cmd.interrupted"))
		cancel()
		select {
		case err := <-errCh:
			if err != nil {
				fmt.Fprintln(errOut, err)
				return 1
			}
		case <-time.After(8 * time.Second):
		}
		return 0
	}
}
