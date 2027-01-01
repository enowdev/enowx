package ui

import "github.com/enowx/enowx/ui/icon"

// trayIconSize is what the artwork is scaled to for the notification area: twice the
// 32 px a 16-point icon takes on a high-density display, which Windows scales down.
const trayIconSize = 64

func (a *App) trayIcon(fallback []byte) []byte {
	if len(a.opts.TrayIcon) != 0 {
		return icon.Scaled(a.opts.TrayIcon, trayIconSize)
	}
	return fallback
}
