//go:build darwin

package app

import _ "embed"

//go:embed assets/icon.png
var iconBytes []byte

func appIcon() []byte { return iconBytes }
