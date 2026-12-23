//go:build linux

package app

import "os"

// configureDisplayBackend selects X11/XWayland for GTK4 when DISPLAY is
// available and the user did not explicitly set GDK_BACKEND. Keeping
// XDG_SESSION_TYPE=wayland intact lets Wails v3 continue using the XDG
// GlobalShortcuts Portal on Wayland while XWayland surfaces support
// always-on-top, exact screen positioning, and XFixes click-through.
func configureDisplayBackend() {
	if os.Getenv("GDK_BACKEND") == "" && os.Getenv("DISPLAY") != "" {
		_ = os.Setenv("GDK_BACKEND", "x11")
	}
}
