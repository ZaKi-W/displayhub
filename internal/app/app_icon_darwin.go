//go:build darwin

package app

import (
	_ "embed"

	"fyne.io/systray"
)

// Menu bar icons: the template image is a black glyph with alpha that macOS
// recolours to match light/dark menu bars; the regular image is the colour tile.
//
//go:embed assets/tray_template.png
var trayTemplateBytes []byte

//go:embed assets/tray_regular.png
var trayRegularBytes []byte

func setTrayIcon() {
	systray.SetTemplateIcon(trayTemplateBytes, trayRegularBytes)
}
