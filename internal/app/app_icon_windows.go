//go:build windows

package app

import (
	_ "embed"

	"fyne.io/systray"
)

//go:embed assets/icon.ico
var iconBytes []byte

func setTrayIcon() {
	systray.SetIcon(iconBytes)
}
